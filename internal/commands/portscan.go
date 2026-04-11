package commands

import (
	"flag"
	"fmt"
	"net"
	"os"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/MuhammadUsmanGM/OpsForge/cmd"
	"github.com/MuhammadUsmanGM/OpsForge/internal/config"
	"github.com/MuhammadUsmanGM/OpsForge/internal/formatter"
	"github.com/MuhammadUsmanGM/OpsForge/internal/logger"
	"github.com/MuhammadUsmanGM/OpsForge/internal/progress"
	"github.com/MuhammadUsmanGM/OpsForge/internal/terminal"
)

func init() {
	cmd.Register(&cmd.Command{
		Name:        "port-scan",
		Description: "Scan TCP ports on a host",
		Usage:       "devtool port-scan [flags] <host>",
		Run:         runPortScan,
	})
}

// PortScanResult holds structured port scan results.
type PortScanResult struct {
	Host         string        `json:"host"`
	PortRange    string        `json:"port_range"`
	OpenPorts    []PortService `json:"open_ports"`
	TotalScanned int           `json:"total_scanned"`
	ScanTime     string        `json:"scan_time_ms"`
}

// PortService represents an open port with its service.
type PortService struct {
	Port    int    `json:"port"`
	Service string `json:"service"`
}

var commonServices = map[int]string{
	21:    "FTP",
	22:    "SSH",
	23:    "Telnet",
	25:    "SMTP",
	53:    "DNS",
	80:    "HTTP",
	110:   "POP3",
	143:   "IMAP",
	443:   "HTTPS",
	445:   "SMB",
	993:   "IMAPS",
	995:   "POP3S",
	3306:  "MySQL",
	3389:  "RDP",
	5432:  "PostgreSQL",
	6379:  "Redis",
	8080:  "HTTP-Alt",
	8443:  "HTTPS-Alt",
	27017: "MongoDB",
}

func runPortScan(args []string) error {
	cfg, _ := config.Load()

	fs := flag.NewFlagSet("port-scan", flag.ContinueOnError)
	ports := fs.String("ports", cfg.PortScanRange, "Port range (e.g. 1-1024)")
	timeout := fs.Int("timeout", int(cfg.PortScanTimeout.Milliseconds()), "Connection timeout in milliseconds")
	concurrency := fs.Int("concurrency", cfg.PortScanConcurrency, "Number of concurrent scans")
	format := fs.String("format", cfg.OutputFormat, "Output format: table, json, yaml")
	quiet := fs.Bool("quiet", cfg.QuietMode, "Suppress progress output")

	if err := fs.Parse(args); err != nil {
		return err
	}

	if fs.NArg() < 1 {
		return fmt.Errorf("host is required\nUsage: %s", "devtool port-scan [flags] <host>")
	}
	host := fs.Arg(0)

	startPort, endPort, err := parsePortRange(*ports)
	if err != nil {
		return err
	}

	terminal.Header("Port Scan")
	fmt.Printf("  Target:  %s\n", terminal.Bold(host))
	fmt.Printf("  Range:   %d-%d\n", startPort, endPort)
	fmt.Printf("  Threads: %d\n\n", *concurrency)

	sem := make(chan struct{}, *concurrency)
	var mu sync.Mutex
	var openPorts []int
	var wg sync.WaitGroup
	timeoutDur := time.Duration(*timeout) * time.Millisecond
	totalPorts := endPort - startPort + 1
	var scanned int64

	startScan := time.Now()

	// Progress bar
	var pb *progress.ProgressBar
	if !*quiet {
		pb = progress.New(int64(totalPorts), "Scanning")
		pb.Start()
	}

	for port := startPort; port <= endPort; port++ {
		wg.Add(1)
		sem <- struct{}{}
		go func(p int) {
			defer wg.Done()
			defer func() { <-sem }()
			defer func() {
				atomic.AddInt64(&scanned, 1)
				if pb != nil {
					pb.Increment(1)
				}
			}()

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

	if pb != nil {
		pb.Finish()
	}

	scanTime := time.Since(startScan)

	// Build structured result
	portScanResult := PortScanResult{
		Host:         host,
		PortRange:    fmt.Sprintf("%d-%d", startPort, endPort),
		TotalScanned: totalPorts,
		ScanTime:     scanTime.Round(time.Millisecond).String(),
	}

	for _, p := range openPorts {
		svc := commonServices[p]
		if svc == "" {
			svc = "unknown"
		}
		portScanResult.OpenPorts = append(portScanResult.OpenPorts, PortService{
			Port:    p,
			Service: svc,
		})
	}

	// Sort open ports
	sort.Slice(portScanResult.OpenPorts, func(i, j int) bool {
		return portScanResult.OpenPorts[i].Port < portScanResult.OpenPorts[j].Port
	})

	// Output based on format
	fmtFlag, err := formatter.ParseFormat(*format)
	if err != nil {
		return err
	}

	switch fmtFlag {
	case formatter.FormatJSON:
		return formatter.Output(os.Stdout, portScanResult, formatter.FormatJSON)
	case formatter.FormatYAML:
		return formatter.Output(os.Stdout, portScanResult, formatter.FormatYAML)
	default:
		printPortScanResult(portScanResult)
	}

	logger.Info("scan complete", "host", host, "open", len(openPorts))
	return nil
}

func printPortScanResult(result PortScanResult) {
	if len(result.OpenPorts) == 0 {
		fmt.Printf("\n  %s\n", terminal.Warning("No open ports found."))
		return
	}

	fmt.Println(terminal.Bold("Open Ports:"))
	fmt.Println()

	// Table with colors
	tb := formatter.TableBuilder{
		Headers: []string{"PORT", "SERVICE", "STATUS"},
	}

	for _, ps := range result.OpenPorts {
		status := terminal.Success("● open")
		tb.AddRow(
			fmt.Sprintf("%d", ps.Port),
			ps.Service,
			status,
		)
	}

	tb.Write(os.Stdout, formatter.FormatTable)

	fmt.Printf("\n  %s in %s\n",
		terminal.Bold(fmt.Sprintf("%d open port(s)", len(result.OpenPorts))),
		result.ScanTime)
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
