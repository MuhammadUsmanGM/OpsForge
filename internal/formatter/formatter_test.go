package formatter

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

func TestParseFormatValid(t *testing.T) {
	tests := []struct {
		input string
		want  Format
		wantErr bool
	}{
		{"table", FormatTable, false},
		{"json", FormatJSON, false},
		{"yaml", FormatYAML, false},
		{"yml", FormatYAML, false},
		{"text", FormatTable, false},
		{"", FormatTable, false},
		{"TABLE", FormatTable, false},
		{"JSON", FormatJSON, false},
		{"invalid", "", true},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got, err := ParseFormat(tt.input)
			if tt.wantErr {
				if err == nil {
					t.Errorf("expected error for %q, got nil", tt.input)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tt.want {
				t.Errorf("expected %q, got %q", tt.want, got)
			}
		})
	}
}

func TestOutputJSON(t *testing.T) {
	data := map[string]any{
		"key": "value",
		"number": 42,
	}

	var buf bytes.Buffer
	err := Output(&buf, data, FormatJSON)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var decoded map[string]any
	if err := json.Unmarshal(buf.Bytes(), &decoded); err != nil {
		t.Fatalf("invalid JSON output: %v", err)
	}

	if decoded["key"] != "value" {
		t.Errorf("expected key=value, got %v", decoded["key"])
	}
}

func TestOutputJSONNested(t *testing.T) {
	data := map[string]any{
		"nested": map[string]any{
			"array": []int{1, 2, 3},
		},
	}

	var buf bytes.Buffer
	err := Output(&buf, data, FormatJSON)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var decoded map[string]any
	if err := json.Unmarshal(buf.Bytes(), &decoded); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}

	if nested, ok := decoded["nested"].(map[string]any); ok {
		if arr, ok := nested["array"].([]any); !ok || len(arr) != 3 {
			t.Errorf("expected nested array with 3 elements, got %v", nested["array"])
		}
	}
}

func TestOutputYAML(t *testing.T) {
	data := map[string]any{
		"key":   "value",
		"number": 42,
	}

	var buf bytes.Buffer
	err := Output(&buf, data, FormatYAML)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	output := buf.String()
	if !strings.Contains(output, "key: value") {
		t.Errorf("expected 'key: value' in YAML output, got %q", output)
	}
	if !strings.Contains(output, "number: 42") {
		t.Errorf("expected 'number: 42' in YAML output, got %q", output)
	}
}

func TestOutputYAMLNested(t *testing.T) {
	data := map[string]any{
		"outer": map[string]any{
			"inner": "value",
		},
	}

	var buf bytes.Buffer
	err := Output(&buf, data, FormatYAML)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	output := buf.String()
	if !strings.Contains(output, "outer:") {
		t.Errorf("expected 'outer:' in output, got %q", output)
	}
	if !strings.Contains(output, "inner:") {
		t.Errorf("expected 'inner:' in output, got %q", output)
	}
}

func TestOutputTable(t *testing.T) {
	data := map[string]any{
		"key": "value",
	}

	var buf bytes.Buffer
	// Table format for generic data returns error
	err := Output(&buf, data, FormatTable)
	if err == nil {
		t.Error("expected error for table format with generic data")
	}
}

func TestTableBuilderJSON(t *testing.T) {
	tb := TableBuilder{
		Headers: []string{"Name", "Age"},
	}
	tb.AddRow("Alice", "30")
	tb.AddRow("Bob", "25")

	var buf bytes.Buffer
	err := tb.Write(&buf, FormatJSON)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var results []map[string]any
	if err := json.Unmarshal(buf.Bytes(), &results); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}

	if len(results) != 2 {
		t.Fatalf("expected 2 rows, got %d", len(results))
	}

	if results[0]["Name"] != "Alice" || results[0]["Age"] != "30" {
		t.Errorf("unexpected first row: %v", results[0])
	}

	if results[1]["Name"] != "Bob" || results[1]["Age"] != "25" {
		t.Errorf("unexpected second row: %v", results[1])
	}
}

func TestTableBuilderTable(t *testing.T) {
	tb := TableBuilder{
		Headers: []string{"Col1", "Col2"},
	}
	tb.AddRow("A", "B")
	tb.AddRow("C", "D")

	var buf bytes.Buffer
	err := tb.Write(&buf, FormatTable)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	output := buf.String()
	if !strings.Contains(output, "Col1") {
		t.Errorf("expected header 'Col1' in output, got %q", output)
	}
	if !strings.Contains(output, "A") {
		t.Errorf("expected value 'A' in output, got %q", output)
	}
}

func TestNeedsQuoting(t *testing.T) {
	tests := []struct {
		input string
		want  bool
	}{
		{"simple", false},
		{"with:colon", true},
		{"true", true},
		{"false", true},
		{"null", true},
		{"", true},
		{"with space", true},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got := needsQuoting(tt.input)
			if got != tt.want {
				t.Errorf("%q: expected %v, got %v", tt.input, tt.want, got)
			}
		})
	}
}
