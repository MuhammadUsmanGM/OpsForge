package commands

import (
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/MuhammadUsmanGM/OpsForge/cmd"
	"github.com/MuhammadUsmanGM/OpsForge/internal/config"
	"github.com/MuhammadUsmanGM/OpsForge/internal/formatter"
	"github.com/MuhammadUsmanGM/OpsForge/internal/logger"
	"github.com/MuhammadUsmanGM/OpsForge/internal/terminal"
)

// stdout is a variable for testability of stdout redirection
var stdout io.Writer = os.Stdout

func init() {
	cmd.Register(&cmd.Command{
		Name:        "http-test",
		Description: "Send an HTTP request and inspect the response",
		Usage:       "devtool http-test [flags] <url>",
		Run:         runHTTPTest,
	})
}

// HTTPTestResult holds the structured result of an HTTP test.
type HTTPTestResult struct {
	URL          string            `json:"url"`
	Method       string            `json:"method"`
	StatusCode   int               `json:"status_code"`
	Status       string            `json:"status"`
	ResponseTime string            `json:"response_time_ms"`
	Headers      map[string]string `json:"headers"`
	Body         string            `json:"body"`
	BodyLength   int               `json:"body_length"`
}

type headerList []string

func (h *headerList) String() string { return strings.Join(*h, ", ") }
func (h *headerList) Set(val string) error {
	*h = append(*h, val)
	return nil
}

func runHTTPTest(args []string) error {
	cfg, _ := config.Load()

	fs := flag.NewFlagSet("http-test", flag.ContinueOnError)
	method := fs.String("method", cfg.HTTPMethod, "HTTP method")
	body := fs.String("body", "", "Request body")
	timeout := fs.Int("timeout", int(cfg.HTTPTimeout.Seconds()), "Timeout in seconds")
	format := fs.String("format", cfg.OutputFormat, "Output format: table, json, yaml")
	var headers headerList
	fs.Var(&headers, "header", "Header in key:value format (repeatable)")

	if err := fs.Parse(args); err != nil {
		return err
	}

	if fs.NArg() < 1 {
		return fmt.Errorf("URL is required\nUsage: %s", "devtool http-test [flags] <url>")
	}
	url := fs.Arg(0)

	var bodyReader io.Reader
	if *body != "" {
		bodyReader = strings.NewReader(*body)
	}

	req, err := http.NewRequest(*method, url, bodyReader)
	if err != nil {
		logger.Error("failed to create request", "error", err)
		return err
	}

	for _, h := range headers {
		parts := strings.SplitN(h, ":", 2)
		if len(parts) != 2 {
			return fmt.Errorf("invalid header format %q, expected key:value", h)
		}
		req.Header.Add(strings.TrimSpace(parts[0]), strings.TrimSpace(parts[1]))
	}

	client := &http.Client{Timeout: time.Duration(*timeout) * time.Second}

	start := time.Now()
	resp, err := client.Do(req)
	elapsed := time.Since(start)
	if err != nil {
		logger.Error("request failed", "error", err)
		return err
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		logger.Error("failed to read body", "error", err)
		return err
	}

	bodyStr := string(data)
	truncated := false
	if len(bodyStr) > 2000 {
		bodyStr = bodyStr[:2000]
		truncated = true
	}

	result := HTTPTestResult{
		URL:          url,
		Method:       *method,
		StatusCode:   resp.StatusCode,
		Status:       resp.Status,
		ResponseTime: elapsed.Round(time.Millisecond).String(),
		Headers:      make(map[string]string),
		Body:         bodyStr,
		BodyLength:   len(data),
	}

	// Flatten headers
	for k, vals := range resp.Header {
		result.Headers[k] = strings.Join(vals, ", ")
	}

	// Output based on format
	fmtFlag, err := formatter.ParseFormat(*format)
	if err != nil {
		return err
	}

	switch fmtFlag {
	case formatter.FormatJSON:
		return formatter.Output(os.Stdout, result, formatter.FormatJSON)
	case formatter.FormatYAML:
		return formatter.Output(os.Stdout, result, formatter.FormatYAML)
	default:
		printHTTPResult(result, elapsed, truncated)
	}

	return nil
}

func printHTTPResult(result HTTPTestResult, elapsed time.Duration, truncated bool) {
	terminal.Header("HTTP Response")

	// Status line with color
	statusColor := terminal.StatusCodeColor(result.StatusCode)
	fmt.Printf("  Status:        %s%s%s\n", statusColor, result.Status, terminal.Reset)

	ms := float64(elapsed.Milliseconds())
	durationColor := terminal.DurationColor(ms)
	fmt.Printf("  Response Time: %s%s%s\n", durationColor, result.ResponseTime, terminal.Reset)
	fmt.Printf("  Body Size:     %d bytes\n", result.BodyLength)
	fmt.Println()

	// Headers
	fmt.Println(terminal.Bold("Response Headers:"))
	for k, v := range result.Headers {
		fmt.Printf("  %s: %s\n", k, v)
	}
	fmt.Println()

	// Body
	fmt.Println(terminal.Bold("Body:"))
	if truncated {
		fmt.Println(result.Body)
		fmt.Println(terminal.Dim("... (truncated, showing first 2000 chars)"))
	} else {
		fmt.Println(result.Body)
	}
}
