package terminal

import (
	"strings"
	"testing"
)

func TestColorizeAddsANSICodes(t *testing.T) {
	// Temporarily enable colors
	old := ColorsEnabled
	ColorsEnabled = true
	defer func() { ColorsEnabled = old }()

	result := Colorize("hello", Red)
	if !strings.Contains(result, "\033[31m") {
		t.Errorf("expected ANSI red code in %q", result)
	}
	if !strings.Contains(result, "\033[0m") {
		t.Errorf("expected reset code in %q", result)
	}
	if !strings.Contains(result, "hello") {
		t.Errorf("expected text 'hello' in %q", result)
	}
}

func TestColorizeDisabled(t *testing.T) {
	old := ColorsEnabled
	ColorsEnabled = false
	defer func() { ColorsEnabled = old }()

	result := Colorize("hello", Red)
	if result != "hello" {
		t.Errorf("expected plain text when colors disabled, got %q", result)
	}
}

func TestStatusCodeColor(t *testing.T) {
	tests := []struct {
		code int
		want string
	}{
		{200, Green},
		{201, Green},
		{301, Cyan},
		{302, Cyan},
		{400, BrightYellow},
		{404, BrightYellow},
		{500, BrightRed},
		{503, BrightRed},
	}

	for _, tt := range tests {
		t.Run(string(rune(tt.code)), func(t *testing.T) {
			got := StatusCodeColor(tt.code)
			if got != tt.want {
				t.Errorf("status %d: expected %q, got %q", tt.code, tt.want, got)
			}
		})
	}
}

func TestDurationColor(t *testing.T) {
	tests := []struct {
		ms   float64
		want string
	}{
		{50, Green},
		{99, Green},
		{100, Cyan},
		{499, Cyan},
		{500, BrightYellow},
		{999, BrightYellow},
		{1000, BrightRed},
		{2000, BrightRed},
	}

	for _, tt := range tests {
		t.Run("", func(t *testing.T) {
			got := DurationColor(tt.ms)
			if got != tt.want {
				t.Errorf("%.0fms: expected %q, got %q", tt.ms, tt.want, got)
			}
		})
	}
}

func TestSuccessFormatsText(t *testing.T) {
	old := ColorsEnabled
	ColorsEnabled = true
	defer func() { ColorsEnabled = old }()

	result := Success("test 42")
	if !strings.Contains(result, "test 42") {
		t.Errorf("expected formatted text in %q", result)
	}
}

func TestErrorFormatsText(t *testing.T) {
	old := ColorsEnabled
	ColorsEnabled = true
	defer func() { ColorsEnabled = old }()

	result := Error("error occurred")
	if !strings.Contains(result, "error occurred") {
		t.Errorf("expected error text in %q", result)
	}
}

func TestWarningFormatsText(t *testing.T) {
	old := ColorsEnabled
	ColorsEnabled = true
	defer func() { ColorsEnabled = old }()

	result := Warning("warning message")
	if !strings.Contains(result, "warning message") {
		t.Errorf("expected warning text in %q", result)
	}
}

func TestBoldAndDim(t *testing.T) {
	old := ColorsEnabled
	ColorsEnabled = true
	defer func() { ColorsEnabled = old }()

	boldResult := Bold("bold text")
	if !strings.Contains(boldResult, "\033[1m") {
		t.Errorf("expected bold ANSI code in %q", boldResult)
	}

	dimResult := Dim("dim text")
	if !strings.Contains(dimResult, "\033[2m") {
		t.Errorf("expected dim ANSI code in %q", dimResult)
	}
}
