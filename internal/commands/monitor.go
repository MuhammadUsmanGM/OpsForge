package commands

import (
	"flag"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"time"

	"devtool/cmd"
	"devtool/internal/logger"
)

func init() {
	cmd.Register(&cmd.Command{
		Name:        "monitor",
		Description: "Continuously monitor a website's availability",
		Usage:       "devtool monitor [flags] <url>",
		Run:         runMonitor,
	})
}

func runMonitor(args []string) error {
	fs := flag.NewFlagSet("monitor", flag.ContinueOnError)
	interval := fs.Int("interval", 5, "Check interval in seconds")
	count := fs.Int("count", 0, "Number of checks (0 = infinite)")
	timeout := fs.Int("timeout", 10, "HTTP timeout in seconds")

	if err := fs.Parse(args); err != nil {
		return err
	}

	if fs.NArg() < 1 {
		return fmt.Errorf("usage: %s", "devtool monitor [flags] <url>")
	}
	url := fs.Arg(0)

	client := &http.Client{Timeout: time.Duration(*timeout) * time.Second}

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt)
	defer signal.Stop(sigCh)

	fmt.Printf("Monitoring %s every %ds (Ctrl+C to stop)\n\n", url, *interval)
	fmt.Printf("%-25s %-12s %s\n", "TIMESTAMP", "STATUS", "RESPONSE TIME")

	ticker := time.NewTicker(time.Duration(*interval) * time.Second)
	defer ticker.Stop()

	check := func() {
		start := time.Now()
		resp, err := client.Get(url)
		elapsed := time.Since(start).Round(time.Millisecond)
		ts := time.Now().Format("2006-01-02 15:04:05")

		if err != nil {
			fmt.Printf("%-25s %-12s %s\n", ts, "ERROR", err)
			logger.Warn("check failed", "url", url, "error", err)
			return
		}
		resp.Body.Close()
		fmt.Printf("%-25s %-12d %s\n", ts, resp.StatusCode, elapsed)
	}

	// First check immediately
	check()
	checks := 1

	for {
		if *count > 0 && checks >= *count {
			break
		}
		select {
		case <-sigCh:
			fmt.Println("\nMonitoring stopped.")
			return nil
		case <-ticker.C:
			check()
			checks++
		}
	}

	logger.Info("monitoring complete", "url", url, "checks", checks)
	return nil
}
