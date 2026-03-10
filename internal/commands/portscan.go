package commands

import (
	"flag"
	"fmt"
	"net"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"devtool/cmd"
	"devtool/internal/logger"
)

func init() {
	cmd.Register(&cmd.Command{
		Name:        "port-scan",
		Description: "Scan TCP ports on a host",
		Usage:       "devtool port-scan [flags] <host>",
		Run:         runPortScan,
	})
}

var commonServices = map[int]string{
	21:   "FTP",
	22:   "SSH",
	23:   "Telnet",
	25:   "SMTP",
	53:   "DNS",
	80:   "HTTP",
	110:  "POP3",
	143:  "IMAP",
	443:  "HTTPS",
	445:  "SMB",
	993:  "IMAPS",
	995:  "POP3S",
	3306: "MySQL",
	3389: "RDP",
	5432: "PostgreSQL",
	6379: "Redis",
	8080: "HTTP-Alt",
	8443: "HTTPS-Alt",
	27017: "MongoDB",
}

func runPortScan(args []string) error {
	fs := flag.NewFlagSet("port-scan", flag.ContinueOnError)
	ports := fs.String("ports", "1-1024", "Port range (e.g. 1-1024)")
	timeout := fs.Int("timeout", 500, "Connection timeout in milliseconds")
	concurrency := fs.Int("concurrency", 100, "Number of concurrent scans")

	if err := fs.Parse(args); err != nil {
		return err
	}

	if fs.NArg() < 1 {
		return fmt.Errorf("usage: %s", "devtool port-scan [flags] <host>")
	}
	host := fs.Arg(0)

	startPort, endPort, err := parsePortRange(*ports)
	if err != nil {
		return err
	}

	fmt.Printf("Scanning %s ports %d-%d ...\n\n", host, startPort, endPort)

	sem := make(chan struct{}, *concurrency)
	var mu sync.Mutex
	var openPorts []int
	var wg sync.WaitGroup
	timeoutDur := time.Duration(*timeout) * time.Millisecond
	totalPorts := endPort - startPort + 1
	var scanned int64

	// Progress reporter
	done := make(chan struct{})
	go func() {
		ticker := time.NewTicker(500 * time.Millisecond)
		defer ticker.Stop()
		for {
			select {
			case <-done:
				fmt.Printf("\rScanning... %d/%d ports completed\n", totalPorts, totalPorts)
				return
			case <-ticker.C:
				cur := atomic.LoadInt64(&scanned)
				pct := float64(cur) / float64(totalPorts) * 100
				fmt.Printf("\rScanning... %d/%d (%.0f%%)", cur, totalPorts, pct)
			}
		}
	}()

	for port := startPort; port <= endPort; port++ {
		wg.Add(1)
		sem <- struct{}{}
		go func(p int) {
			defer wg.Done()
			defer func() { <-sem }()
			defer atomic.AddInt64(&scanned, 1)

			addr := net.JoinHostPort(host, strconv.Itoa(p))
			conn, err := net.DialTimeout("tcp", addr, timeoutDur)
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
	close(done)

	if len(openPorts) == 0 {
		fmt.Println("No open ports found.")
		return nil
	}

	sort.Ints(openPorts)
	fmt.Printf("%-8s %s\n", "PORT", "SERVICE")
	for _, p := range openPorts {
		svc := commonServices[p]
		if svc == "" {
			svc = "unknown"
		}
		fmt.Printf("%-8d %s\n", p, svc)
	}
	fmt.Printf("\n%d open port(s) found.\n", len(openPorts))

	logger.Info("scan complete", "host", host, "open", len(openPorts))
	return nil
}

func parsePortRange(s string) (int, int, error) {
	parts := strings.SplitN(s, "-", 2)
	if len(parts) != 2 {
		return 0, 0, fmt.Errorf("invalid port range %q, expected start-end", s)
	}
	start, err := strconv.Atoi(strings.TrimSpace(parts[0]))
	if err != nil {
		return 0, 0, fmt.Errorf("invalid start port: %v", err)
	}
	end, err := strconv.Atoi(strings.TrimSpace(parts[1]))
	if err != nil {
		return 0, 0, fmt.Errorf("invalid end port: %v", err)
	}
	if start < 1 || end > 65535 || start > end {
		return 0, 0, fmt.Errorf("port range must be between 1-65535 with start <= end")
	}
	return start, end, nil
}
