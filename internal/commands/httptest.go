package commands

import (
	"flag"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"devtool/cmd"
	"devtool/internal/logger"
)

func init() {
	cmd.Register(&cmd.Command{
		Name:        "http-test",
		Description: "Send an HTTP request and inspect the response",
		Usage:       "devtool http-test [flags] <url>",
		Run:         runHTTPTest,
	})
}

type headerList []string

func (h *headerList) String() string { return strings.Join(*h, ", ") }
func (h *headerList) Set(val string) error {
	*h = append(*h, val)
	return nil
}

func runHTTPTest(args []string) error {
	fs := flag.NewFlagSet("http-test", flag.ContinueOnError)
	method := fs.String("method", "GET", "HTTP method")
	body := fs.String("body", "", "Request body")
	timeout := fs.Int("timeout", 10, "Timeout in seconds")
	var headers headerList
	fs.Var(&headers, "header", "Header in key:value format (repeatable)")

	if err := fs.Parse(args); err != nil {
		return err
	}

	if fs.NArg() < 1 {
		return fmt.Errorf("usage: %s", "devtool http-test [flags] <url>")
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

	fmt.Printf("Status:        %s\n", resp.Status)
	fmt.Printf("Response Time: %s\n", elapsed.Round(time.Millisecond))
	fmt.Println()

	fmt.Println("Response Headers:")
	for k, vals := range resp.Header {
		for _, v := range vals {
			fmt.Printf("  %s: %s\n", k, v)
		}
	}
	fmt.Println()

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		logger.Error("failed to read body", "error", err)
		return err
	}

	bodyStr := string(data)
	if len(bodyStr) > 500 {
		bodyStr = bodyStr[:500] + "\n... (truncated)"
	}
	fmt.Println("Body:")
	fmt.Println(bodyStr)

	return nil
}
