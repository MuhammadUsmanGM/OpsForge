package commands

import (
	"flag"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"time"

	"github.com/MuhammadUsmanGM/OpsForge/cmd"
	"github.com/MuhammadUsmanGM/OpsForge/internal/config"
	"github.com/MuhammadUsmanGM/OpsForge/internal/formatter"
	"github.com/MuhammadUsmanGM/OpsForge/internal/logger"
	"github.com/MuhammadUsmanGM/OpsForge/internal/terminal"
)

func init() {
	cmd.Register(&cmd.Command{
		Name:        "monitor",
		Description: "Continuously monitor a website's availability",
		Usage:       "devtool monitor [flags] <url>",
		Run:         runMonitor,
	})
}

// MonitorResult holds structured monitor results.
type MonitorResult struct {
	URL             string        `json:"url"`
	Checks          []CheckResult `json:"checks"`
	TotalChecks     int           `json:"total_checks"`
	Successful      int           `json:"successful"`
	Failed          int           `json:"failed"`
	AvgResponseTime string        `json:"avg_response_time_ms"`
}

// CheckResult holds a single check result.
type CheckResult struct {
	Timestamp    string `json:"timestamp"`
	StatusCode   int    `json:"status_code"`
	ResponseTime string `json:"response_time_ms"`
	Success      bool   `json:"success"`
	Error        string `json:"error,omitempty"`
}

func runMonitor(args []string) error {
	cfg, _ := config.Load()

	fs := flag.NewFlagSet("monitor", flag.ContinueOnError)
	interval := fs.Int("interval", int(cfg.MonitorInterval.Seconds()), "Check interval in seconds")
	count := fs.Int("count", cfg.MonitorCount, "Number of checks (0 = infinite)")
	timeout := fs.Int("timeout", int(cfg.MonitorTimeout.Seconds()), "HTTP timeout in seconds")
	format := fs.String("format", cfg.OutputFormat, "Output format: table, json, yaml")

	if err := fs.Parse(args); err != nil {
		return err
	}

	if fs.NArg() < 1 {
		return fmt.Errorf("URL is required\nUsage: %s", "devtool monitor [flags] <url>")
	}
	url := fs.Arg(0)

	client := &http.Client{Timeout: time.Duration(*timeout) * time.Second}

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt)
	defer signal.Stop(sigCh)

	terminal.Header("Website Monitor")
	fmt.Printf("  Target:   %s\n", terminal.Bold(url))
	fmt.Printf("  Interval: %ds\n", *interval)
	if *count > 0 {
		fmt.Printf("  Checks:   %d\n", *count)
	} else {
		fmt.Printf("  Checks:   infinite (Ctrl+C to stop)\n")
	}
	fmt.Println()

	var checks []CheckResult
	var successful, failed int
	var totalResponseTime time.Duration

	checkNum := 0

	check := func() {
		checkNum++
		start := time.Now()
		resp, err := client.Get(url)
		elapsed := time.Since(start)
		ts := time.Now().Format("2006-01-02 15:04:05")

		totalResponseTime += elapsed

		cr := CheckResult{
			Timestamp:    ts,
			ResponseTime: elapsed.Round(time.Millisecond).String(),
		}

		if err != nil {
			failed++
			cr.Success = false
			cr.Error = err.Error()
			fmt.Printf("  [%s] %-25s %s %s\n",
				terminal.Error("FAIL"), ts, terminal.Dim(elapsed.Round(time.Millisecond).String()), terminal.Error(err.Error()))
			logger.Warn("check failed", "url", url, "error", err)
		} else {
			resp.Body.Close()
			cr.StatusCode = resp.StatusCode
			cr.Success = resp.StatusCode >= 200 && resp.StatusCode < 400

			if cr.Success {
				successful++
				statusColor := terminal.StatusCodeColor(resp.StatusCode)
				fmt.Printf("  [%s] %-25s %s%s%s %s\n",
					terminal.Success("OK"), ts, statusColor, resp.Status, terminal.Reset, elapsed.Round(time.Millisecond))
			} else {
				failed++
				fmt.Printf("  [%s] %-25s %s %s\n",
					terminal.Error("ERR"), ts, terminal.Error(fmt.Sprintf("%d", resp.StatusCode)), elapsed.Round(time.Millisecond))
			}
		}

		checks = append(checks, cr)
	}

	// First check immediately
	check()

	ticker := time.NewTicker(time.Duration(*interval) * time.Second)
	defer ticker.Stop()

	for {
		if *count > 0 && checkNum >= *count {
			break
		}
		select {
		case <-sigCh:
			fmt.Println()
			logger.Info("monitoring stopped by user", "url", url, "checks", checkNum)
			break
		case <-ticker.C:
			check()
		}
	}

	// Summary
	fmt.Println()
	terminal.Separator()
	fmt.Println(terminal.Bold("Summary"))

	avgResponseTime := "N/A"
	if checkNum > 0 {
		avgResponseTime = (totalResponseTime / time.Duration(checkNum)).Round(time.Millisecond).String()
	}

	// Output based on format
	fmtFlag, err := formatter.ParseFormat(*format)
	if err != nil {
		return err
	}

	monitorResult := MonitorResult{
		URL:             url,
		Checks:          checks,
		TotalChecks:     checkNum,
		Successful:      successful,
		Failed:          failed,
		AvgResponseTime: avgResponseTime,
	}

	switch fmtFlag {
	case formatter.FormatJSON:
		return formatter.Output(os.Stdout, monitorResult, formatter.FormatJSON)
	case formatter.FormatYAML:
		return formatter.Output(os.Stdout, monitorResult, formatter.FormatYAML)
	default:
		fmt.Printf("  Total Checks:     %d\n", checkNum)
		fmt.Printf("  Successful:       %s\n", terminal.Success(fmt.Sprintf("%d", successful)))
		fmt.Printf("  Failed:           %s\n", terminal.Error(fmt.Sprintf("%d", failed)))
		fmt.Printf("  Avg Response Time: %s\n", avgResponseTime)
	}

	logger.Info("monitoring complete", "url", url, "checks", checkNum)
	return nil
}
