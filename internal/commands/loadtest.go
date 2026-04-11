package commands

import (
	"flag"
	"fmt"
	"net/http"
	"os"
	"sort"
	"sync"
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
		Name:        "load-test",
		Description: "Run HTTP load tests against a URL",
		Usage:       "devtool load-test [flags] <url>",
		Run:         runLoadTest,
	})
}

type loadResult struct {
	StatusCode   int           `json:"status_code"`
	Duration     time.Duration `json:"duration_ms"`
	Success      bool          `json:"success"`
}

// LoadTestReport holds the structured load test report.
type LoadTestReport struct {
	URL             string            `json:"url"`
	Method          string            `json:"method"`
	TotalRequests   int               `json:"total_requests"`
	Successful      int               `json:"successful"`
	Failed          int               `json:"failed"`
	TotalTime       string            `json:"total_time_ms"`
	RequestsPerSec  float64           `json:"requests_per_sec"`
	ResponseTimes   ResponseTimeStats `json:"response_times"`
	StatusCodes     map[string]int    `json:"status_code_distribution"`
}

// ResponseTimeStats holds response time statistics.
type ResponseTimeStats struct {
	Min    string `json:"min_ms"`
	Max    string `json:"max_ms"`
	Avg    string `json:"avg_ms"`
	Median string `json:"median_ms"`
	P95    string `json:"p95_ms"`
	P99    string `json:"p99_ms"`
}

func runLoadTest(args []string) error {
	cfg, _ := config.Load()

	fs := flag.NewFlagSet("load-test", flag.ContinueOnError)
	n := fs.Int("n", cfg.LoadTestRequests, "Total number of requests")
	c := fs.Int("c", cfg.LoadTestConcurrency, "Number of concurrent workers")
	method := fs.String("method", cfg.LoadTestMethod, "HTTP method")
	timeout := fs.Int("timeout", int(cfg.LoadTestTimeout.Seconds()), "Request timeout in seconds")
	format := fs.String("format", cfg.OutputFormat, "Output format: table, json, yaml")
	output := fs.String("output", "", "Output file path (e.g., results.json)")
	quiet := fs.Bool("quiet", cfg.QuietMode, "Suppress progress output")

	if err := fs.Parse(args); err != nil {
		return err
	}

	if fs.NArg() < 1 {
		return fmt.Errorf("URL is required\nUsage: %s", "devtool load-test [flags] <url>")
	}
	url := fs.Arg(0)

	logger.Info("Starting load test", "url", url, "requests", *n, "concurrency", *c, "method", *method)

	client := &http.Client{
		Timeout: time.Duration(*timeout) * time.Second,
	}

	jobs := make(chan int, *n)
	results := make(chan loadResult, *n)

	start := time.Now()

	// Progress bar
	var pb *progress.ProgressBar
	if !*quiet {
		pb = progress.New(int64(*n), "Load Test").WithSuffix(fmt.Sprintf("→ %s", url))
		pb.Start()
	}

	var wg sync.WaitGroup
	for i := 0; i < *c; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range jobs {
				reqStart := time.Now()
				req, err := http.NewRequest(*method, url, nil)
				if err != nil {
					results <- loadResult{Success: false, Duration: time.Since(reqStart)}
					if pb != nil {
						pb.Increment(1)
					}
					continue
				}
				resp, err := client.Do(req)
				duration := time.Since(reqStart)
				if err != nil {
					results <- loadResult{Success: false, Duration: duration}
					if pb != nil {
						pb.Increment(1)
					}
					continue
				}
				resp.Body.Close()
				results <- loadResult{
					StatusCode: resp.StatusCode,
					Duration:   duration,
					Success:    true,
				}
				if pb != nil {
					pb.Increment(1)
				}
			}
		}()
	}

	for i := 0; i < *n; i++ {
		jobs <- i
	}
	close(jobs)

	go func() {
		wg.Wait()
		close(results)
	}()

	var allResults []loadResult
	for r := range results {
		allResults = append(allResults, r)
	}

	if pb != nil {
		pb.Finish()
	}

	totalTime := time.Since(start)

	// Build report
	report := buildLoadTestReport(allResults, totalTime, url, *method)

	// Output based on format
	fmtFlag, err := formatter.ParseFormat(*format)
	if err != nil {
		return err
	}

	switch fmtFlag {
	case formatter.FormatJSON:
		if *output != "" {
			if err := formatter.OutputToFile(*output, report, formatter.FormatJSON); err != nil {
				return err
			}
			fmt.Printf("Results written to %s\n", *output)
		} else {
			return formatter.Output(os.Stdout, report, formatter.FormatJSON)
		}
	case formatter.FormatYAML:
		if *output != "" {
			if err := formatter.OutputToFile(*output, report, formatter.FormatYAML); err != nil {
				return err
			}
			fmt.Printf("Results written to %s\n", *output)
		} else {
			return formatter.Output(os.Stdout, report, formatter.FormatYAML)
		}
	default:
		printLoadTestReport(report)
	}

	return nil
}

func buildLoadTestReport(results []loadResult, totalTime time.Duration, url, method string) LoadTestReport {
	total := len(results)
	var successful, failed int
	statusCodes := make(map[int]int)
	var durations []time.Duration

	for _, r := range results {
		if r.Success {
			successful++
			statusCodes[r.StatusCode]++
			durations = append(durations, r.Duration)
		} else {
			failed++
		}
	}

	sort.Slice(durations, func(i, j int) bool {
		return durations[i] < durations[j]
	})

	report := LoadTestReport{
		URL:            url,
		Method:         method,
		TotalRequests:  total,
		Successful:     successful,
		Failed:         failed,
		TotalTime:      totalTime.Round(time.Millisecond).String(),
		RequestsPerSec: float64(total) / totalTime.Seconds(),
		StatusCodes:    make(map[string]int),
	}

	if len(durations) > 0 {
		var sum time.Duration
		for _, d := range durations {
			sum += d
		}
		avg := sum / time.Duration(len(durations))

		report.ResponseTimes = ResponseTimeStats{
			Min:    durations[0].Round(time.Millisecond).String(),
			Max:    durations[len(durations)-1].Round(time.Millisecond).String(),
			Avg:    avg.Round(time.Millisecond).String(),
			Median: percentile(durations, 50).Round(time.Millisecond).String(),
			P95:    percentile(durations, 95).Round(time.Millisecond).String(),
			P99:    percentile(durations, 99).Round(time.Millisecond).String(),
		}
	}

	// Status codes as strings for JSON
	for code, count := range statusCodes {
		report.StatusCodes[fmt.Sprintf("%d", code)] = count
	}

	return report
}

func printLoadTestReport(report LoadTestReport) {
	terminal.Header("Load Test Results")

	fmt.Printf("  Target:         %s (%s)\n", report.URL, report.Method)
	fmt.Printf("  Total Requests: %d\n", report.TotalRequests)

	// Success/failure with colors
	var successColor, failColor string
	if report.Failed == 0 {
		successColor = terminal.Success(fmt.Sprintf("%d", report.Successful))
		failColor = terminal.Dim(fmt.Sprintf("%d", report.Failed))
	} else {
		successColor = terminal.Success(fmt.Sprintf("%d", report.Successful))
		failColor = terminal.Error(fmt.Sprintf("%d", report.Failed))
	}
	fmt.Printf("  Successful:     %s\n", successColor)
	fmt.Printf("  Failed:         %s\n", failColor)
	fmt.Printf("  Total Time:     %s\n", report.TotalTime)
	fmt.Printf("  Requests/sec:   %.2f\n", report.RequestsPerSec)
	fmt.Println()

	// Response times
	fmt.Println(terminal.Bold("Response Times:"))
	fmt.Printf("  Min:    %s\n", report.ResponseTimes.Min)
	fmt.Printf("  Max:    %s\n", report.ResponseTimes.Max)
	fmt.Printf("  Avg:    %s\n", report.ResponseTimes.Avg)
	fmt.Printf("  Median: %s\n", report.ResponseTimes.Median)
	fmt.Printf("  P95:    %s\n", report.ResponseTimes.P95)
	fmt.Printf("  P99:    %s\n", report.ResponseTimes.P99)
	fmt.Println()

	// Status code distribution
	fmt.Println(terminal.Bold("Status Code Distribution:"))
	codes := make([]string, 0, len(report.StatusCodes))
	for code := range report.StatusCodes {
		codes = append(codes, code)
	}
	sort.Strings(codes)
	for _, code := range codes {
		count := report.StatusCodes[code]
		fmt.Printf("  [%s] %d responses\n", code, count)
	}
}

func percentile(sorted []time.Duration, p float64) time.Duration {
	if len(sorted) == 0 {
		return 0
	}
	idx := int(float64(len(sorted)-1) * p / 100)
	return sorted[idx]
}
