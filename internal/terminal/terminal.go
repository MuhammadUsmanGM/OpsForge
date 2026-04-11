package terminal

import (
	"fmt"
	"os"
	"runtime"
	"strings"
)

// ANSI color codes
const (
	Reset   = "\033[0m"
	CodeBold    = "\033[1m"
	CodeDim     = "\033[2m"
	Underline = "\033[4m"

	Black   = "\033[30m"
	Red     = "\033[31m"
	Green   = "\033[32m"
	Yellow  = "\033[33m"
	Blue    = "\033[34m"
	Magenta = "\033[35m"
	Cyan    = "\033[36m"
	White   = "\033[37m"

	BgRed     = "\033[41m"
	BgGreen   = "\033[42m"
	BgYellow  = "\033[43m"
	BgBlue    = "\033[44m"

	// Bright variants
	BrightRed     = "\033[91m"
	BrightGreen   = "\033[92m"
	BrightYellow  = "\033[93m"
	BrightBlue    = "\033[94m"
	BrightCyan    = "\033[96m"
)

// ColorsEnabled tracks whether ANSI colors should be used.
// Auto-detected on init based on NO_COLOR env var and terminal type.
var ColorsEnabled = true

func init() {
	if os.Getenv("NO_COLOR") != "" {
		ColorsEnabled = false
	}
	// Disable on Windows CMD (non-ConHost terminals) by default if TERM is not set
	if runtime.GOOS == "windows" && os.Getenv("TERM") == "" {
		// Modern Windows 10+ supports ANSI, but older ones don't.
		// We keep it enabled since Windows Terminal is common.
	}
}

// Colorize wraps text with ANSI color codes.
// If ColorsEnabled is false, returns text unchanged.
func Colorize(text, color string) string {
	if !ColorsEnabled {
		return text
	}
	return color + text + Reset
}

// Success wraps text in green color.
func Success(text string) string {
	return Colorize(text, Green)
}

// Error wraps text in bright red color.
func Error(text string) string {
	return Colorize(text, BrightRed)
}

// Warning wraps text in bright yellow color.
func Warning(text string) string {
	return Colorize(text, BrightYellow)
}

// Info wraps text in cyan color.
func Info(text string) string {
	return Colorize(text, Cyan)
}

// Bold wraps text in bold.
func Bold(text string) string {
	return Colorize(text, CodeBold)
}

// Dim wraps text as dimmed/secondary.
func Dim(text string) string {
	return Colorize(text, CodeDim)
}

// StatusCodeColor returns the appropriate color for an HTTP status code.
func StatusCodeColor(code int) string {
	switch {
	case code >= 200 && code < 300:
		return Green
	case code >= 300 && code < 400:
		return Cyan
	case code >= 400 && code < 500:
		return BrightYellow
	case code >= 500:
		return BrightRed
	default:
		return White
	}
}

// DurationColor returns color based on duration (fast=green, slow=red).
func DurationColor(ms float64) string {
	switch {
	case ms < 100:
		return Green
	case ms < 500:
		return Cyan
	case ms < 1000:
		return BrightYellow
	default:
		return BrightRed
	}
}

// Header prints a colored section header.
func Header(title string) {
	fmt.Printf("\n%s%s%s\n", CodeBold, title, Reset)
}

// Separator prints a colored separator line.
func Separator() {
	fmt.Printf("%s%s%s\n", CodeDim, "────────────────────────────────────────────────", Reset)
}

// PrintKeyValue prints a key-value pair with aligned formatting.
func PrintKeyValue(key, value string) {
	fmt.Printf("  %s%s%s  %s\n", CodeDim, key, Reset, value)
}

// PrintTable prints a table with headers and rows.
func PrintTable(headers []string, rows [][]string) {
	if len(rows) == 0 {
		return
	}

	// Calculate column widths
	widths := make([]int, len(headers))
	for i, h := range headers {
		widths[i] = len(h)
	}
	for _, row := range rows {
		for i, cell := range row {
			if i < len(widths) && len(cell) > widths[i] {
				widths[i] = len(cell)
			}
		}
	}

	// Print headers
	for i, h := range headers {
		if i > 0 {
			fmt.Print("  ")
		}
		fmt.Printf("%-*s", widths[i], h)
	}
	fmt.Println()

	// Print separator
	for i, w := range widths {
		if i > 0 {
			fmt.Print("  ")
		}
		fmt.Print(strings.Repeat("─", w))
	}
	fmt.Println()

	// Print rows
	for _, row := range rows {
		for i, cell := range row {
			if i > 0 {
				fmt.Print("  ")
			}
			if i < len(widths) {
				fmt.Printf("%-*s", widths[i], cell)
			} else {
				fmt.Print(cell)
			}
		}
		fmt.Println()
	}
}
