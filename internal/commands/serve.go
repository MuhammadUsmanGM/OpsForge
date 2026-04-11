package commands

import (
	"crypto/tls"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/signal"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/MuhammadUsmanGM/OpsForge/cmd"
	"github.com/MuhammadUsmanGM/OpsForge/internal/config"
	"github.com/MuhammadUsmanGM/OpsForge/internal/metrics"
	"github.com/MuhammadUsmanGM/OpsForge/internal/terminal"
)

func init() {
	cmd.Register(&cmd.Command{
		Name:        "serve",
		Description: "Start HTTP server exposing DevTool commands as REST API",
		Usage:       "devtool serve [flags]",
		Run:         runServe,
	})
}

// APIServer wraps the HTTP server for DevTool commands.
type APIServer struct {
	server       *http.Server
	metrics      *metrics.Registry
	mu           sync.Mutex
	requestCount int64
	startTime    time.Time
}

var (
	srvRuntimeGOOS = runtime.GOOS
	srvRuntimeArch = runtime.GOARCH
)

func runServe(args []string) error {
	_, _ = config.Load()

	fs := flag.NewFlagSet("serve", flag.ContinueOnError)
	host := fs.String("host", "127.0.0.1", "Host to bind to")
	port := fs.Int("port", 8080, "Port to listen on")
	enableMetrics := fs.Bool("metrics", true, "Enable /metrics endpoint")
	cors := fs.Bool("cors", false, "Enable CORS headers")

	if err := fs.Parse(args); err != nil {
		return err
	}

	addr := fmt.Sprintf("%s:%d", *host, *port)

	terminal.Header("DevTool API Server")
	fmt.Printf("  Starting server on %s\n", terminal.Bold(addr))
	fmt.Printf("  Metrics: %s\n", boolStatus(*enableMetrics))
	fmt.Printf("  CORS:    %s\n", boolStatus(*cors))
	fmt.Println()

	srv := &APIServer{
		metrics:   metrics.New(),
		startTime: time.Now(),
	}

	mux := http.NewServeMux()

	// API routes
	mux.HandleFunc("/api/v1/", srv.apiHandler)
	mux.HandleFunc("/api/v1/health", srv.healthHandler)

	// Tool endpoints
	mux.HandleFunc("/api/v1/http-test", srv.httpTestHandler)
	mux.HandleFunc("/api/v1/load-test", srv.loadTestHandler)
	mux.HandleFunc("/api/v1/port-scan", srv.portScanHandler)
	mux.HandleFunc("/api/v1/cert-expiry", srv.certExpiryHandler)
	mux.HandleFunc("/api/v1/dns-check", srv.dnsCheckHandler)

	// Status and metrics
	mux.HandleFunc("/api/v1/status", srv.statusHandler)
	if *enableMetrics {
		mux.HandleFunc("/metrics", srv.prometheusHandler)
	}

	// Root - API info
	mux.HandleFunc("/", srv.rootHandler)

	var handler http.Handler = mux
	if *cors {
		handler = corsMiddleware(mux)
	}

	srv.server = &http.Server{
		Addr:         addr,
		Handler:      handler,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Handle graceful shutdown
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)

	go func() {
		<-sigCh
		fmt.Println()
		terminal.Info("Shutting down server...")
		srv.server.Close()
	}()

	fmt.Printf("  API docs: http://%s/\n", addr)
	if *enableMetrics {
		fmt.Printf("  Metrics:  http://%s/metrics\n", addr)
	}
	fmt.Println()
	fmt.Println("  Press Ctrl+C to stop")
	fmt.Println()

	// Start listener
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		return fmt.Errorf("failed to bind to %s: %w", addr, err)
	}

	fmt.Printf("  Server ready!\n\n")

	if err := srv.server.Serve(listener); err != nil && err != http.ErrServerClosed {
		return fmt.Errorf("server error: %w", err)
	}

	return nil
}

func (srv *APIServer) rootHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	srv.trackRequest()

	apiInfo := map[string]any{
		"name":    "DevTool API",
		"version": Version,
		"endpoints": []string{
			"GET  /api/v1/health",
			"GET  /api/v1/status",
			"POST /api/v1/http-test",
			"POST /api/v1/load-test",
			"POST /api/v1/port-scan",
			"GET  /api/v1/cert-expiry?host=example.com&port=443",
			"GET  /api/v1/dns-check?domain=example.com",
		},
		"documentation": "https://github.com/MuhammadUsmanGM/OpsForge",
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(apiInfo)
}

func (srv *APIServer) healthHandler(w http.ResponseWriter, r *http.Request) {
	srv.trackRequest()

	health := map[string]any{
		"status":    "healthy",
		"uptime":    time.Since(srv.startTime).String(),
		"requests":  srv.requestCount,
		"timestamp": time.Now().UTC().Format(time.RFC3339),
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(health)
}

func (srv *APIServer) statusHandler(w http.ResponseWriter, r *http.Request) {
	srv.trackRequest()

	status := map[string]any{
		"version":        Version,
		"go_version":     runtime.Version(),
		"os_arch":        fmt.Sprintf("%s/%s", srvRuntimeGOOS, srvRuntimeArch),
		"uptime":         time.Since(srv.startTime).String(),
		"total_requests": srv.requestCount,
		"commands":       cmd.CommandCount(),
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(status)
}

func (srv *APIServer) prometheusHandler(w http.ResponseWriter, r *http.Request) {
	srv.trackRequest()

	w.Header().Set("Content-Type", "text/plain; version=0.0.4")
	srv.metrics.WritePrometheus(w)
}

func (srv *APIServer) apiHandler(w http.ResponseWriter, r *http.Request) {
	srv.trackRequest()

	resp := map[string]any{
		"error":   "Unknown endpoint",
		"message": "See GET / for available endpoints",
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusNotFound)
	json.NewEncoder(w).Encode(resp)
}

func (srv *APIServer) httpTestHandler(w http.ResponseWriter, r *http.Request) {
	srv.trackRequest()

	if r.Method != http.MethodPost && r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	var req struct {
		URL     string            `json:"url"`
		Method  string            `json:"method"`
		Headers map[string]string `json:"headers,omitempty"`
		Body    string            `json:"body,omitempty"`
		Timeout int               `json:"timeout"`
	}

	if r.Method == http.MethodPost {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			writeError(w, http.StatusBadRequest, "failed to read body")
			return
		}
		if err := json.Unmarshal(body, &req); err != nil {
			writeError(w, http.StatusBadRequest, "invalid JSON")
			return
		}
	} else {
		req.URL = r.URL.Query().Get("url")
		req.Method = r.URL.Query().Get("method")
		req.Timeout, _ = strconv.Atoi(r.URL.Query().Get("timeout"))
	}

	if req.URL == "" {
		writeError(w, http.StatusBadRequest, "url is required")
		return
	}

	if req.Method == "" {
		req.Method = "GET"
	}
	if req.Timeout == 0 {
		req.Timeout = 10
	}

	var bodyReader io.Reader
	if req.Body != "" {
		bodyReader = strings.NewReader(req.Body)
	}

	httpReq, err := http.NewRequest(req.Method, req.URL, bodyReader)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	for k, v := range req.Headers {
		httpReq.Header.Set(k, v)
	}

	client := &http.Client{Timeout: time.Duration(req.Timeout) * time.Second}
	respStart := time.Now()
	resp, err := client.Do(httpReq)
	duration := time.Since(respStart)

	if err != nil {
		srv.metrics.Observe("http_test_duration", "HTTP test request duration", float64(duration.Milliseconds()), map[string]string{
			"url":    req.URL,
			"status": "error",
		})

		writeJSON(w, map[string]any{
			"url":         req.URL,
			"method":      req.Method,
			"error":       err.Error(),
			"duration_ms": duration.Milliseconds(),
			"timestamp":   time.Now().UTC().Format(time.RFC3339),
		})
		return
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)

	srv.metrics.Observe("http_test_duration", "HTTP test request duration", float64(duration.Milliseconds()), map[string]string{
		"url":    req.URL,
		"status": fmt.Sprintf("%d", resp.StatusCode),
	})

	writeJSON(w, map[string]any{
		"url":         req.URL,
		"method":      req.Method,
		"status_code": resp.StatusCode,
		"status":      resp.Status,
		"duration_ms": duration.Milliseconds(),
		"headers":     resp.Header,
		"body":        string(body),
		"body_length": len(body),
		"timestamp":   time.Now().UTC().Format(time.RFC3339),
	})
}

func (srv *APIServer) loadTestHandler(w http.ResponseWriter, r *http.Request) {
	srv.trackRequest()

	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "POST required")
		return
	}

	var req struct {
		URL         string `json:"url"`
		Requests    int    `json:"requests"`
		Concurrency int    `json:"concurrency"`
		Method      string `json:"method"`
		Timeout     int    `json:"timeout"`
	}

	body, err := io.ReadAll(r.Body)
	if err != nil {
		writeError(w, http.StatusBadRequest, "failed to read body")
		return
	}

	if err := json.Unmarshal(body, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON")
		return
	}

	if req.URL == "" {
		writeError(w, http.StatusBadRequest, "url is required")
		return
	}

	if req.Requests == 0 {
		req.Requests = 100
	}
	if req.Concurrency == 0 {
		req.Concurrency = 10
	}
	if req.Method == "" {
		req.Method = "GET"
	}
	if req.Timeout == 0 {
		req.Timeout = 10
	}

	client := &http.Client{Timeout: time.Duration(req.Timeout) * time.Second}
	start := time.Now()

	type result struct {
		StatusCode int
		Duration   time.Duration
		Success    bool
	}

	jobs := make(chan int, req.Requests)
	results := make(chan result, req.Requests)

	var wg sync.WaitGroup
	for i := 0; i < req.Concurrency; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range jobs {
				reqStart := time.Now()
				httpReq, err := http.NewRequest(req.Method, req.URL, nil)
				if err != nil {
					results <- result{Success: false, Duration: time.Since(reqStart)}
					continue
				}
				resp, err := client.Do(httpReq)
				duration := time.Since(reqStart)
				if err != nil {
					results <- result{Success: false, Duration: duration}
					continue
				}
				resp.Body.Close()
				results <- result{
					StatusCode: resp.StatusCode,
					Duration:   duration,
					Success:    true,
				}
			}
		}()
	}

	for i := 0; i < req.Requests; i++ {
		jobs <- i
	}
	close(jobs)

	go func() {
		wg.Wait()
		close(results)
	}()

	var allResults []result
	for res := range results {
		allResults = append(allResults, res)
	}

	totalTime := time.Since(start)

	var successful, failed int
	var durations []time.Duration
	statusCodes := make(map[int]int)

	for _, res := range allResults {
		if res.Success {
			successful++
			statusCodes[res.StatusCode]++
			durations = append(durations, res.Duration)
		} else {
			failed++
		}
	}

	srv.metrics.Observe("load_test_duration", "Load test total duration", float64(totalTime.Milliseconds()), map[string]string{
		"url": req.URL,
	})

	writeJSON(w, map[string]any{
		"url":              req.URL,
		"method":           req.Method,
		"total_requests":   req.Requests,
		"successful":       successful,
		"failed":           failed,
		"total_time_ms":    totalTime.Milliseconds(),
		"requests_per_sec": float64(req.Requests) / totalTime.Seconds(),
		"timestamp":        time.Now().UTC().Format(time.RFC3339),
	})
}

func (srv *APIServer) portScanHandler(w http.ResponseWriter, r *http.Request) {
	srv.trackRequest()

	host := r.URL.Query().Get("host")
	ports := r.URL.Query().Get("ports")
	if host == "" {
		writeError(w, http.StatusBadRequest, "host is required")
		return
	}
	if ports == "" {
		ports = "1-1024"
	}

	startPort, endPort, err := parsePortRange(ports)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	start := time.Now()
	var openPorts []int
	var mu sync.Mutex
	var wg sync.WaitGroup

	timeout := 500 * time.Millisecond
	sem := make(chan struct{}, 100)

	for port := startPort; port <= endPort; port++ {
		wg.Add(1)
		sem <- struct{}{}
		go func(p int) {
			defer wg.Done()
			defer func() { <-sem }()

			addr := net.JoinHostPort(host, strconv.Itoa(p))
			conn, err := net.DialTimeout("tcp", addr, timeout)
			if err != nil {
				return
			}
			conn.Close()

			mu.Lock()
			openPorts = append(openPorts, p)
			mu.Unlock()
		}(port)
	}
	wg.Wait()

	duration := time.Since(start)

	srv.metrics.Observe("port_scan_duration", "Port scan duration", float64(duration.Milliseconds()), map[string]string{
		"host": host,
	})

	writeJSON(w, map[string]any{
		"host":          host,
		"port_range":    ports,
		"open_ports":    openPorts,
		"total_scanned": endPort - startPort + 1,
		"scan_time_ms":  duration.Milliseconds(),
		"timestamp":     time.Now().UTC().Format(time.RFC3339),
	})
}

func (srv *APIServer) certExpiryHandler(w http.ResponseWriter, r *http.Request) {
	srv.trackRequest()

	host := r.URL.Query().Get("host")
	port := r.URL.Query().Get("port")
	if host == "" {
		writeError(w, http.StatusBadRequest, "host is required")
		return
	}
	if port == "" {
		port = "443"
	}

	conn, err := tlsDial(host, port)
	if err != nil {
		writeError(w, http.StatusBadGateway, err.Error())
		return
	}
	defer conn.Close()

	state := conn.ConnectionState()
	if len(state.PeerCertificates) == 0 {
		writeError(w, http.StatusInternalServerError, "no certificates returned")
		return
	}

	cert := state.PeerCertificates[0]
	now := time.Now()
	daysUntilExpiry := cert.NotAfter.Sub(now).Hours() / 24

	writeJSON(w, map[string]any{
		"host":              host,
		"port":              port,
		"subject":           cert.Subject.CommonName,
		"issuer":            cert.Issuer.CommonName,
		"not_before":        cert.NotBefore.Format("2006-01-02"),
		"not_after":         cert.NotAfter.Format("2006-01-02"),
		"days_until_expiry": daysUntilExpiry,
		"is_expired":        cert.NotAfter.Before(now),
		"dns_names":         cert.DNSNames,
		"timestamp":         now.UTC().Format(time.RFC3339),
	})
}

func (srv *APIServer) dnsCheckHandler(w http.ResponseWriter, r *http.Request) {
	srv.trackRequest()

	domain := r.URL.Query().Get("domain")
	if domain == "" {
		writeError(w, http.StatusBadRequest, "domain is required")
		return
	}

	start := time.Now()
	ips, err := net.LookupIP(domain)
	duration := time.Since(start)

	if err != nil {
		writeError(w, http.StatusBadGateway, err.Error())
		return
	}

	var ipStrings []string
	for _, ip := range ips {
		ipStrings = append(ipStrings, ip.String())
	}

	srv.metrics.Observe("dns_check_duration", "DNS check duration", float64(duration.Milliseconds()), map[string]string{
		"domain": domain,
	})

	writeJSON(w, map[string]any{
		"domain":      domain,
		"ips":         ipStrings,
		"count":       len(ipStrings),
		"duration_ms": duration.Milliseconds(),
		"timestamp":   time.Now().UTC().Format(time.RFC3339),
	})
}

func (srv *APIServer) trackRequest() {
	srv.mu.Lock()
	srv.requestCount++
	srv.mu.Unlock()
}

func writeJSON(w http.ResponseWriter, data any) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(data)
}

func writeError(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(map[string]any{
		"error":   http.StatusText(status),
		"message": message,
	})
}

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		next.ServeHTTP(w, r)
	})
}

func tlsDial(host, port string) (*tls.Conn, error) {
	return tls.Dial("tcp", net.JoinHostPort(host, port), &tls.Config{
		ServerName:         host,
		InsecureSkipVerify: true,
	})
}

func boolStatus(b bool) string {
	if b {
		return terminal.Success("enabled")
	}
	return terminal.Dim("disabled")
}
