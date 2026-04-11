package metrics

import (
	"fmt"
	"io"
	"sort"
	"strings"
	"sync"
	"time"
)

// MetricType represents the type of metric.
type MetricType string

const (
	CounterType   MetricType = "counter"
	GaugeType     MetricType = "gauge"
	HistogramType MetricType = "histogram"
	SummaryType   MetricType = "summary"
)

// Metric holds a single metric value.
type Metric struct {
	Name   string
	Type   MetricType
	Help   string
	Value  float64
	Labels map[string]string
}

// Registry stores and manages metrics.
type Registry struct {
	mu      sync.RWMutex
	metrics []Metric
	started time.Time
}

// New creates a new metrics registry.
func New() *Registry {
	return &Registry{
		started: time.Now(),
	}
}

// Counter increments a counter metric.
func (r *Registry) Counter(name, help string, labels map[string]string) {
	r.mu.Lock()
	defer r.mu.Unlock()

	// Find existing metric and increment
	for i, m := range r.metrics {
		if m.Name == name && labelsEqual(m.Labels, labels) {
			r.metrics[i].Value++
			return
		}
	}

	// Create new counter
	r.metrics = append(r.metrics, Metric{
		Name:   name,
		Type:   CounterType,
		Help:   help,
		Value:  1,
		Labels: labels,
	})
}

// Gauge sets a gauge metric.
func (r *Registry) Gauge(name, help string, value float64, labels map[string]string) {
	r.mu.Lock()
	defer r.mu.Unlock()

	for i, m := range r.metrics {
		if m.Name == name && labelsEqual(m.Labels, labels) {
			r.metrics[i].Value = value
			return
		}
	}

	r.metrics = append(r.metrics, Metric{
		Name:   name,
		Type:   GaugeType,
		Help:   help,
		Value:  value,
		Labels: labels,
	})
}

// Observe records an observation for a histogram/summary metric.
func (r *Registry) Observe(name, help string, value float64, labels map[string]string) {
	r.mu.Lock()
	defer r.mu.Unlock()

	// Find or create
	for i, m := range r.metrics {
		if m.Name == name && labelsEqual(m.Labels, labels) {
			// For simplicity, store count and sum as separate metrics
			r.metrics[i].Value += value
			return
		}
	}

	r.metrics = append(r.metrics, Metric{
		Name:   name + "_sum",
		Type:   SummaryType,
		Help:   help,
		Value:  value,
		Labels: labels,
	})

	r.metrics = append(r.metrics, Metric{
		Name:   name + "_count",
		Type:   SummaryType,
		Help:   help + " (count)",
		Value:  1,
		Labels: labels,
	})
}

// WritePrometheus writes metrics in Prometheus exposition format.
func (r *Registry) WritePrometheus(w io.Writer) error {
	r.mu.RLock()
	defer r.mu.RUnlock()

	// Group metrics by name for proper formatting
	grouped := make(map[string][]Metric)
	var names []string

	for _, m := range r.metrics {
		if _, ok := grouped[m.Name]; !ok {
			names = append(names, m.Name)
		}
		grouped[m.Name] = append(grouped[m.Name], m)
	}

	sort.Strings(names)

	// Write uptime metric
	uptime := time.Since(r.started).Seconds()
	fmt.Fprintf(w, "# HELP devtool_uptime_seconds Time since process started\n")
	fmt.Fprintf(w, "# TYPE devtool_uptime_seconds gauge\n")
	fmt.Fprintf(w, "devtool_uptime_seconds %.2f\n", uptime)
	fmt.Fprintf(w, "\n")

	for _, name := range names {
		metrics := grouped[name]
		if len(metrics) == 0 {
			continue
		}

		// Write HELP
		fmt.Fprintf(w, "# HELP %s %s\n", sanitizeName(name), metrics[0].Help)

		// Write TYPE
		metricType := "gauge"
		if metrics[0].Type == CounterType {
			metricType = "counter"
		} else if metrics[0].Type == SummaryType {
			metricType = "summary"
		}
		fmt.Fprintf(w, "# TYPE %s %s\n", sanitizeName(name), metricType)

		// Write values
		for _, m := range metrics {
			fmt.Fprintf(w, "%s%s %.6g\n", sanitizeName(name), formatLabels(m.Labels), m.Value)
		}
		fmt.Fprintf(w, "\n")
	}

	return nil
}

// CommandMetrics tracks metrics for a specific command execution.
type CommandMetrics struct {
	Command    string        `json:"command"`
	Duration   time.Duration `json:"duration_ms"`
	Success    bool          `json:"success"`
	Timestamp  time.Time     `json:"timestamp"`
	Labels     map[string]string `json:"labels,omitempty"`
}

// ExecutionTracker tracks command executions for metrics.
type ExecutionTracker struct {
	mu         sync.Mutex
	executions []CommandMetrics
	total      int64
	errors     int64
}

// NewExecutionTracker creates a new execution tracker.
func NewExecutionTracker() *ExecutionTracker {
	return &ExecutionTracker{}
}

// Record records a command execution.
func (et *ExecutionTracker) Record(cmd string, duration time.Duration, success bool, labels map[string]string) {
	et.mu.Lock()
	defer et.mu.Unlock()

	et.total++
	if !success {
		et.errors++
	}

	et.executions = append(et.executions, CommandMetrics{
		Command:   cmd,
		Duration:  duration,
		Success:   success,
		Timestamp: time.Now(),
		Labels:    labels,
	})
}

// Summary returns execution statistics.
func (et *ExecutionTracker) Summary() map[string]any {
	et.mu.Lock()
	defer et.mu.Unlock()

	return map[string]any{
		"total_executions": et.total,
		"total_errors":     et.errors,
		"success_rate":     float64(et.total-et.errors) / float64(et.total) * 100,
		"executions":       et.executions,
	}
}

func labelsEqual(a, b map[string]string) bool {
	if len(a) != len(b) {
		return false
	}
	for k, v := range a {
		if b[k] != v {
			return false
		}
	}
	return true
}

func labelKey(labels map[string]string) string {
	var parts []string
	for k, v := range labels {
		parts = append(parts, k+"="+v)
	}
	sort.Strings(parts)
	return strings.Join(parts, ",")
}

func formatLabels(labels map[string]string) string {
	if len(labels) == 0 {
		return ""
	}

	var parts []string
	for k, v := range labels {
		parts = append(parts, fmt.Sprintf("%s=%q", k, v))
	}
	sort.Strings(parts)
	return "{" + strings.Join(parts, ",") + "}"
}

func sanitizeName(name string) string {
	// Replace non-alphanumeric chars with underscore
	var result strings.Builder
	for _, c := range name {
		if (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '_' || c == ':' {
			result.WriteRune(c)
		} else {
			result.WriteRune('_')
		}
	}
	return result.String()
}
