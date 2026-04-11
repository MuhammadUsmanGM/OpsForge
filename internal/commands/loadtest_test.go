package commands

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestRunLoadTestSuccess(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	err := runLoadTest([]string{"-n", "10", "-c", "2", srv.URL})
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
}

func TestRunLoadTestMissingURL(t *testing.T) {
	err := runLoadTest([]string{})
	if err == nil {
		t.Fatal("expected error for missing URL")
	}
}

func TestRunLoadTestJSONOutput(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	// Just verify it doesn't error with JSON format
	err := runLoadTest([]string{"-n", "20", "-c", "5", "-format", "json", "-quiet", srv.URL})
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
}

func TestRunLoadTestAllSuccessful(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	err := runLoadTest([]string{"-n", "5", "-c", "2", "-quiet", srv.URL})
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
}

func TestRunLoadTestConnectionError(t *testing.T) {
	err := runLoadTest([]string{"-n", "5", "-c", "2", "-quiet", "http://localhost:65535"})
	if err != nil {
		t.Fatalf("expected no error (errors should be in results), got %v", err)
	}
}

func TestRunLoadTestHTTPMethod(t *testing.T) {
	var gotMethod string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	err := runLoadTest([]string{"-n", "1", "-c", "1", "-method", "POST", "-quiet", srv.URL})
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}

	if gotMethod != "POST" {
		t.Errorf("expected method POST, got %s", gotMethod)
	}
}

func TestPercentile(t *testing.T) {
	tests := []struct {
		name     string
		input    []int64
		p        float64
		expected int64
	}{
		{"median of 5", []int64{10, 20, 30, 40, 50}, 50, 30},
		{"p95 of 20", []int64{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20}, 95, 19},
		{"p99 of 100", []int64{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94, 95, 96, 97, 98, 99, 100}, 99, 99},
		{"empty slice", []int64{}, 50, 0},
		{"single element", []int64{42}, 50, 42},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			durations := make([]time.Duration, len(tt.input))
			for i, v := range tt.input {
				durations[i] = time.Duration(v) * time.Millisecond
			}

			result := percentile(durations, tt.p)
			if result != time.Duration(tt.expected)*time.Millisecond {
				t.Errorf("expected %dms, got %s", tt.expected, result)
			}
		})
	}
}

func TestLoadTestReportStructure(t *testing.T) {
	// Test that LoadTestReport marshals to valid JSON
	report := LoadTestReport{
		URL:            "http://example.com",
		Method:         "GET",
		TotalRequests:  100,
		Successful:     98,
		Failed:         2,
		TotalTime:      "1.5s",
		RequestsPerSec: 66.67,
		ResponseTimes: ResponseTimeStats{
			Min:    "10ms",
			Max:    "500ms",
			Avg:    "50ms",
			Median: "45ms",
			P95:    "120ms",
			P99:    "300ms",
		},
		StatusCodes: map[string]int{"200": 98},
	}

	data, err := json.Marshal(report)
	if err != nil {
		t.Fatalf("failed to marshal LoadTestReport: %v", err)
	}

	var result map[string]any
	if err := json.Unmarshal(data, &result); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}

	// Verify required fields
	requiredFields := []string{"url", "method", "total_requests", "successful", "failed", "total_time_ms", "requests_per_sec", "response_times", "status_code_distribution"}
	for _, field := range requiredFields {
		if _, ok := result[field]; !ok {
			t.Errorf("missing required field: %s", field)
		}
	}

	// Verify response_times structure
	if responseTimes, ok := result["response_times"].(map[string]any); ok {
		rtFields := []string{"min_ms", "max_ms", "avg_ms", "median_ms", "p95_ms", "p99_ms"}
		for _, field := range rtFields {
			if _, ok := responseTimes[field]; !ok {
				t.Errorf("missing response_times field: %s", field)
			}
		}
	} else {
		t.Error("response_times should be an object")
	}
}
