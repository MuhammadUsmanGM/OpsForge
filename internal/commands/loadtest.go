package commands

import (
	"flag"
	"fmt"
	"net/http"
	"sort"
	"sync"
	"time"

	"devtool/cmd"
	"devtool/internal/logger"
)

func init() {
	cmd.Register(&cmd.Command{
		Name:        "load-test",
		Description: "Run HTTP load tests against a URL",
		Usage:       "devtool load-test [flags] <url>",
		Run:         runLoadTest,
	})
}

type result struct {
	StatusCode   int
	Duration     time.Duration
	Success      bool
}

func runLoadTest(args []string) error {
	fs := flag.NewFlagSet("load-test", flag.ContinueOnError)
	n := fs.Int("n", 100, "Total number of requests")
	c := fs.Int("c", 10, "Number of concurrent workers")
	method := fs.String("method", "GET", "HTTP method")
	timeout := fs.Int("timeout", 10, "Request timeout in seconds")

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
	results := make(chan result, *n)

	start := time.Now()

	var wg sync.WaitGroup
	for i := 0; i < *c; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range jobs {
				reqStart := time.Now()
				req, err := http.NewRequest(*method, url, nil)
				if err != nil {
					results <- result{Success: false, Duration: time.Since(reqStart)}
					continue
				}
				resp, err := client.Do(req)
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

	for i := 0; i < *n; i++ {
		jobs <- i
	}
	close(jobs)

	go func() {
		wg.Wait()
		close(results)
	}()

	var allResults []result
	for r := range results {
		allResults = append(allResults, r)
	}

	totalTime := time.Since(start)
	printReport(allResults, totalTime)
	return nil
}

func printReport(results []result, totalTime time.Duration) {
	total := len(results)
	if total == 0 {
		logger.Warn("No results to report")
		return
	}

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

	fmt.Println("\n--- Load Test Results ---")
	fmt.Printf("Total requests:    %d\n", total)
	fmt.Printf("Successful:        %d\n", successful)
	fmt.Printf("Failed:            %d\n", failed)
	fmt.Printf("Total time:        %s\n", totalTime.Round(time.Millisecond))
	fmt.Printf("Requests/sec:      %.2f\n", float64(total)/totalTime.Seconds())

	if len(durations) > 0 {
		var sum time.Duration
		for _, d := range durations {
			sum += d
		}
		avg := sum / time.Duration(len(durations))

		fmt.Println("\nResponse Times:")
		fmt.Printf("  Min:    %s\n", durations[0].Round(time.Millisecond))
		fmt.Printf("  Max:    %s\n", durations[len(durations)-1].Round(time.Millisecond))
		fmt.Printf("  Avg:    %s\n", avg.Round(time.Millisecond))
		fmt.Printf("  Median: %s\n", percentile(durations, 50).Round(time.Millisecond))
		fmt.Printf("  P95:    %s\n", percentile(durations, 95).Round(time.Millisecond))
		fmt.Printf("  P99:    %s\n", percentile(durations, 99).Round(time.Millisecond))
	}

	fmt.Println("\nStatus Code Distribution:")
	codes := make([]int, 0, len(statusCodes))
	for code := range statusCodes {
		codes = append(codes, code)
	}
	sort.Ints(codes)
	for _, code := range codes {
		fmt.Printf("  [%d] %d responses\n", code, statusCodes[code])
	}
}

func percentile(sorted []time.Duration, p float64) time.Duration {
	if len(sorted) == 0 {
		return 0
	}
	idx := int(float64(len(sorted)-1) * p / 100)
	return sorted[idx]
}
