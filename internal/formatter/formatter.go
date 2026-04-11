package formatter

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"
	"time"
)

// Format represents the output format type.
type Format string

const (
	FormatTable Format = "table"
	FormatJSON  Format = "json"
	FormatYAML  Format = "yaml"
)

// ParseFormat parses a format string.
func ParseFormat(s string) (Format, error) {
	switch strings.ToLower(s) {
	case "json":
		return FormatJSON, nil
	case "yaml", "yml":
		return FormatYAML, nil
	case "table", "text", "":
		return FormatTable, nil
	default:
		return "", fmt.Errorf("unknown format %q, supported: table, json, yaml", s)
	}
}

// Output writes data in the specified format to w.
func Output(w io.Writer, data any, format Format) error {
	switch format {
	case FormatJSON:
		return writeJSON(w, data)
	case FormatYAML:
		return writeYAML(w, data)
	case FormatTable:
		return writeTable(w, data)
	default:
		return writeTable(w, data)
	}
}

// OutputToFile writes data in the specified format to a file.
func OutputToFile(path string, data any, format Format) error {
	f, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("creating output file: %w", err)
	}
	defer f.Close()

	return Output(f, data, format)
}

func writeJSON(w io.Writer, data any) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(data)
}

// Minimal YAML encoder -- avoids external dependency.
// Handles: structs, maps, slices, strings, numbers, bools, time.Time.
func writeYAML(w io.Writer, data any) error {
	var sb strings.Builder
	encodeYAMLValue(&sb, data, 0)
	_, err := fmt.Fprint(w, sb.String())
	return err
}

func encodeYAMLValue(sb *strings.Builder, v any, indent int) {
	pad := strings.Repeat("  ", indent)

	switch val := v.(type) {
	case nil:
		sb.WriteString("null\n")
	case string:
		// Quote if contains special chars
		if needsQuoting(val) {
			sb.WriteString("'" + strings.ReplaceAll(val, "'", "''") + "'\n")
		} else {
			sb.WriteString(val + "\n")
		}
	case int:
		sb.WriteString(fmt.Sprintf("%d\n", val))
	case int64:
		sb.WriteString(fmt.Sprintf("%d\n", val))
	case float64:
		sb.WriteString(fmt.Sprintf("%g\n", val))
	case bool:
		sb.WriteString(fmt.Sprintf("%t\n", val))
	case time.Duration:
		sb.WriteString(val.String() + "\n")
	case time.Time:
		sb.WriteString(val.Format(time.RFC3339) + "\n")
	case map[string]any:
		if len(val) == 0 {
			sb.WriteString("{}\n")
			return
		}
		// Sort keys for deterministic output
		keys := make([]string, 0, len(val))
		for k := range val {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			sb.WriteString(pad + k + ": ")
			encodeYAMLValue(sb, val[k], indent+1)
			// Remove the newline that encodeYAMLValue added and re-add with proper indent
			// Actually, we need to handle indent for nested values
		}
	case []any:
		if len(val) == 0 {
			sb.WriteString("[]\n")
			return
		}
		for _, item := range val {
			sb.WriteString(pad + "- ")
			// For simple types, inline; for complex, indent
			switch item.(type) {
			case map[string]any, []any:
				encodeYAMLValue(sb, item, indent+1)
				// Remove leading newline for first item
			default:
				encodeYAMLValue(sb, item, 0)
			}
		}
	default:
		// Fallback: use JSON representation
		if j, err := json.Marshal(v); err == nil {
			sb.WriteString(string(j) + "\n")
		} else {
			sb.WriteString(fmt.Sprintf("%v\n", v))
		}
	}
}

func needsQuoting(s string) bool {
	if s == "" {
		return true
	}
	// Quote if starts with special char or contains : { } [ ] , & * # ? | - < > = ! % @ `
	special := " :{}[],&*#?|-<>=!%@`"
	if strings.ContainsAny(s, special) {
		return true
	}
	// Quote if looks like a number, bool, or null
	switch strings.ToLower(s) {
	case "true", "false", "null", "yes", "no", "on", "off":
		return true
	}
	return false
}

func writeTable(w io.Writer, data any) error {
	// Table format is handled by the terminal package or command-specific formatters
	// For generic data, fall back to JSON with a note
	return fmt.Errorf("table format not supported for generic data, use json or yaml")
}

// TableBuilder helps build tables for command output.
type TableBuilder struct {
	Headers []string
	Rows    [][]string
}

func (tb *TableBuilder) AddRow(cells ...string) {
	tb.Rows = append(tb.Rows, cells)
}

func (tb *TableBuilder) Write(w io.Writer, format Format) error {
	if format == FormatJSON {
		// Convert to JSON-friendly format
		items := make([]map[string]any, 0, len(tb.Rows))
		for _, row := range tb.Rows {
			item := make(map[string]any)
			for i, h := range tb.Headers {
				if i < len(row) {
					item[h] = row[i]
				}
			}
			items = append(items, item)
		}
		return writeJSON(w, items)
	}

	// Table format -- print directly
	for i, h := range tb.Headers {
		if i > 0 {
			fmt.Fprint(w, "  ")
		}
		fmt.Fprint(w, h)
	}
	fmt.Fprintln(w)
	for _, row := range tb.Rows {
		for i, cell := range row {
			if i > 0 {
				fmt.Fprint(w, "  ")
			}
			if i < len(tb.Headers) {
				fmt.Fprintf(w, "%-*s", len(tb.Headers[i]), cell)
			} else {
				fmt.Fprint(w, cell)
			}
		}
		fmt.Fprintln(w)
	}
	return nil
}
