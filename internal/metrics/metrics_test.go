package metrics

import (
	"bytes"
	"strings"
	"testing"
)

func TestNewRegistry(t *testing.T) {
	r := New()
	if r == nil {
		t.Fatal("expected non-nil registry")
	}
}

func TestCounter(t *testing.T) {
	r := New()

	r.Counter("requests_total", "Total requests", nil)
	r.Counter("requests_total", "Total requests", nil)
	r.Counter("requests_total", "Total requests", nil)

	// Should have one metric with value 3
	if len(r.metrics) != 1 {
		t.Fatalf("expected 1 metric, got %d", len(r.metrics))
	}

	if r.metrics[0].Value != 3 {
		t.Errorf("expected counter value 3, got %.0f", r.metrics[0].Value)
	}
}

func TestCounterWithLabels(t *testing.T) {
	r := New()

	r.Counter("requests_total", "Total requests", map[string]string{"method": "GET"})
	r.Counter("requests_total", "Total requests", map[string]string{"method": "POST"})
	r.Counter("requests_total", "Total requests", map[string]string{"method": "GET"})

	// Should have two metrics (one for GET, one for POST)
	if len(r.metrics) != 2 {
		t.Fatalf("expected 2 metrics, got %d", len(r.metrics))
	}
}

func TestGauge(t *testing.T) {
	r := New()

	r.Gauge("connections", "Active connections", 10, nil)
	r.Gauge("connections", "Active connections", 20, nil)

	if len(r.metrics) != 1 {
		t.Fatalf("expected 1 metric, got %d", len(r.metrics))
	}

	if r.metrics[0].Value != 20 {
		t.Errorf("expected gauge value 20, got %.0f", r.metrics[0].Value)
	}
}

func TestObserve(t *testing.T) {
	r := New()

	r.Observe("request_duration", "Request duration", 100, nil)
	r.Observe("request_duration", "Request duration", 200, nil)

	// Each Observe call creates _sum and _count, so 2 calls = 4 metrics
	// After second call, _count gets incremented
	if len(r.metrics) < 2 {
		t.Fatalf("expected at least 2 metrics, got %d", len(r.metrics))
	}
}

func TestWritePrometheus(t *testing.T) {
	r := New()

	r.Counter("requests_total", "Total requests", map[string]string{"method": "GET"})
	r.Gauge("connections", "Active connections", 42, nil)
	r.Observe("duration", "Request duration", 100, nil)

	var buf bytes.Buffer
	if err := r.WritePrometheus(&buf); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	output := buf.String()

	// Check uptime metric exists
	if !strings.Contains(output, "devtool_uptime_seconds") {
		t.Error("expected uptime metric in output")
	}

	// Check counter
	if !strings.Contains(output, "requests_total") {
		t.Error("expected requests_total metric in output")
	}

	// Check gauge
	if !strings.Contains(output, "connections") {
		t.Error("expected connections metric in output")
	}

	// Verify Prometheus format
	if !strings.Contains(output, "# HELP") {
		t.Error("expected # HELP comments in output")
	}
	if !strings.Contains(output, "# TYPE") {
		t.Error("expected # TYPE comments in output")
	}
}

func TestLabelsEqual(t *testing.T) {
	tests := []struct {
		name string
		a    map[string]string
		b    map[string]string
		want bool
	}{
		{"equal", map[string]string{"k": "v"}, map[string]string{"k": "v"}, true},
		{"different values", map[string]string{"k": "v1"}, map[string]string{"k": "v2"}, false},
		{"different keys", map[string]string{"k1": "v"}, map[string]string{"k2": "v"}, false},
		{"empty", map[string]string{}, map[string]string{}, true},
		{"nil", nil, nil, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := labelsEqual(tt.a, tt.b)
			if got != tt.want {
				t.Errorf("expected %v, got %v", tt.want, got)
			}
		})
	}
}

func TestSanitizeName(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"valid_name", "valid_name"},
		{"name-with-dashes", "name_with_dashes"},
		{"name.with.dots", "name_with_dots"},
		{"name:with:colons", "name:with:colons"},
		{"UPPERCASE", "UPPERCASE"},
		{"123", "123"},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got := sanitizeName(tt.input)
			if got != tt.want {
				t.Errorf("expected %q, got %q", tt.want, got)
			}
		})
	}
}

func TestExecutionTracker(t *testing.T) {
	et := NewExecutionTracker()

	et.Record("http-test", 100_000_000, true, nil)
	et.Record("http-test", 200_000_000, true, nil)
	et.Record("port-scan", 500_000_000, false, nil)

	summary := et.Summary()

	if summary["total_executions"] != int64(3) {
		t.Errorf("expected 3 executions, got %v", summary["total_executions"])
	}

	if summary["total_errors"] != int64(1) {
		t.Errorf("expected 1 error, got %v", summary["total_errors"])
	}

	rate := summary["success_rate"].(float64)
	expectedRate := float64(2) / float64(3) * 100
	if rate < expectedRate-1 || rate > expectedRate+1 {
		t.Errorf("expected success rate ~%.0f%%, got %.0f%%", expectedRate, rate)
	}
}
