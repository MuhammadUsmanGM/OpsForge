package commands

import (
	"context"
	"flag"
	"fmt"
	"net"
	"os"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/MuhammadUsmanGM/OpsForge/cmd"
	"github.com/MuhammadUsmanGM/OpsForge/internal/config"
	"github.com/MuhammadUsmanGM/OpsForge/internal/formatter"
	"github.com/MuhammadUsmanGM/OpsForge/internal/terminal"
)

func init() {
	cmd.Register(&cmd.Command{
		Name:        "dns-check",
		Description: "Check DNS propagation and resolution",
		Usage:       "devtool dns-check [flags] <domain>",
		Run:         runDNSCheck,
	})
}

// DNSResult holds DNS query results from multiple servers.
type DNSResult struct {
	Domain    string              `json:"domain"`
	RecordType string             `json:"record_type"`
	Results   []DNSServerResult   `json:"servers"`
	QueryTime time.Duration       `json:"query_time_ms"`
}

// DNSServerResult holds result from a single DNS server.
type DNSServerResult struct {
	Server    string   `json:"server"`
	IPs       []string `json:"ips"`
	Resolved  bool     `json:"resolved"`
	Error     string   `json:"error,omitempty"`
	Latency   string   `json:"latency_ms"`
}

// Well-known public DNS servers.
var publicDNSServers = []string{
	"8.8.8.8",       // Google Primary
	"8.8.4.4",       // Google Secondary
	"1.1.1.1",       // Cloudflare Primary
	"1.0.0.1",       // Cloudflare Secondary
	"9.9.9.9",       // Quad9
	"208.67.222.222", // OpenDNS
}

func runDNSCheck(args []string) error {
	cfg, _ := config.Load()

	fs := flag.NewFlagSet("dns-check", flag.ContinueOnError)
	servers := fs.String("servers", "", "Comma-separated DNS servers to check (default: public DNS)")
	format := fs.String("format", cfg.OutputFormat, "Output format: table, json, yaml")
	timeout := fs.Int("timeout", int(cfg.DNSTimeout.Seconds()), "Query timeout in seconds")
	recordType := fs.String("type", "A", "DNS record type (A, AAAA, CNAME, MX, NS, TXT)")

	if err := fs.Parse(args); err != nil {
		return err
	}

	if fs.NArg() < 1 {
		return fmt.Errorf("domain is required\nUsage: %s", "devtool dns-check [flags] <domain>")
	}

	domain := fs.Arg(0)

	terminal.Header("DNS Resolution Check")
	fmt.Printf("Domain: %s (%s)\n\n", terminal.Bold(domain), *recordType)

	// Determine servers to test
	var testServers []string
	if *servers != "" {
		testServers = strings.Split(*servers, ",")
		for i, s := range testServers {
			testServers[i] = strings.TrimSpace(s)
		}
	} else {
		testServers = publicDNSServers
	}

	timeoutDur := time.Duration(*timeout) * time.Second

	// Query all servers concurrently
	var mu sync.Mutex
	var results []DNSServerResult
	var wg sync.WaitGroup

	startAll := time.Now()

	for _, srv := range testServers {
		wg.Add(1)
		go func(server string) {
			defer wg.Done()
			result := queryDNS(server, domain, *recordType, timeoutDur)
			mu.Lock()
			results = append(results, result)
			mu.Unlock()
		}(srv)
	}
	wg.Wait()

	totalTime := time.Since(startAll)

	// Sort results by server
	sort.Slice(results, func(i, j int) bool {
		return results[i].Server < results[j].Server
	})

	dnsResult := DNSResult{
		Domain:     domain,
		RecordType: *recordType,
		Results:    results,
		QueryTime:  totalTime,
	}

	// Output
	fmtFlag, err := formatter.ParseFormat(*format)
	if err != nil {
		return err
	}

	switch fmtFlag {
	case formatter.FormatJSON:
		return formatter.Output(os.Stdout, dnsResult, formatter.FormatJSON)
	case formatter.FormatYAML:
		return formatter.Output(os.Stdout, dnsResult, formatter.FormatYAML)
	default:
		printDNSTable(dnsResult)
	}

	return nil
}

func queryDNS(server, domain, recordType string, timeout time.Duration) DNSServerResult {
	start := time.Now()

	// Use net.Resolver with custom dialer to specific DNS server
	dialer := net.Dialer{Timeout: timeout}
	conn, err := dialer.Dial("udp", net.JoinHostPort(server, "53"))
	if err != nil {
		return DNSServerResult{
			Server:   server,
			Resolved: false,
			Error:    err.Error(),
			Latency:  time.Since(start).String(),
		}
	}
	conn.Close()

	// Use Go's default resolver but with specific server
	r := &net.Resolver{
		PreferGo: true,
		Dial: func(ctx context.Context, network, address string) (net.Conn, error) {
			return net.DialTimeout("udp", net.JoinHostPort(server, "53"), timeout)
		},
	}

	// Create a context with timeout
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	type lookupResult struct {
		ips []string
		err error
	}

	lookupCh := make(chan lookupResult, 1)
	go func() {
		var ips []string
		var err error
		switch strings.ToUpper(recordType) {
		case "A", "AAAA":
			ipAddrs, err := r.LookupIPAddr(ctx, domain)
			if err == nil {
				for _, ip := range ipAddrs {
					ips = append(ips, ip.IP.String())
				}
			}
		case "CNAME":
			cname, err := r.LookupCNAME(ctx, domain)
			if err == nil && cname != "" {
				ips = []string{cname}
			}
		case "MX":
			mxs, err := r.LookupMX(ctx, domain)
			if err == nil {
				for _, mx := range mxs {
					ips = append(ips, fmt.Sprintf("%d %s", mx.Pref, mx.Host))
				}
			}
		case "NS":
			nss, err := r.LookupNS(ctx, domain)
			if err == nil {
				for _, ns := range nss {
					ips = append(ips, ns.Host)
				}
			}
		case "TXT":
			txts, err := r.LookupTXT(ctx, domain)
			if err == nil {
				ips = txts
			}
		default:
			ipAddrs, err := r.LookupIPAddr(ctx, domain)
			if err == nil {
				for _, ip := range ipAddrs {
					ips = append(ips, ip.IP.String())
				}
			}
		}
		lookupCh <- lookupResult{ips: ips, err: err}
	}()

	select {
	case res := <-lookupCh:
		if res.err != nil {
			return DNSServerResult{
				Server:   server,
				Resolved: false,
				Error:    res.err.Error(),
				Latency:  time.Since(start).String(),
			}
		}
		return DNSServerResult{
			Server:   server,
			IPs:      res.ips,
			Resolved: len(res.ips) > 0,
			Latency:  time.Since(start).Round(time.Millisecond).String(),
		}
	case <-time.After(timeout):
		return DNSServerResult{
			Server:   server,
			Resolved: false,
			Error:    "timeout",
			Latency:  timeout.String(),
		}
	}
}

func printDNSTable(result DNSResult) {
	// Summary
	var resolved, failed int
	for _, r := range result.Results {
		if r.Resolved {
			resolved++
		} else {
			failed++
		}
	}

	fmt.Printf("  DNS Servers:  %d queried, %s resolved, %s failed\n",
		len(result.Results),
		terminal.Success(fmt.Sprintf("%d", resolved)),
		terminal.Error(fmt.Sprintf("%d", failed)))
	fmt.Printf("  Total Time:   %s\n", result.QueryTime.Round(time.Millisecond))
	fmt.Println()

	// Results table
	tb := formatter.TableBuilder{
		Headers: []string{"SERVER", "STATUS", "RESULT", "LATENCY"},
	}

	for _, r := range result.Results {
		var status, res string
		if r.Resolved {
			status = terminal.Success("✓")
			if len(r.IPs) <= 2 {
				res = strings.Join(r.IPs, ", ")
			} else {
				res = fmt.Sprintf("%s (+%d more)", strings.Join(r.IPs[:2], ", "), len(r.IPs)-2)
			}
		} else {
			status = terminal.Error("✗")
			res = terminal.Dim(r.Error)
		}

		tb.AddRow(r.Server, status, res, r.Latency)
	}

	tb.Write(os.Stdout, formatter.FormatTable)
	fmt.Println()
}
