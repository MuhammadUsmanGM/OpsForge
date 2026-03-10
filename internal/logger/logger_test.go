package logger

import "testing"

func TestLogNotNil(t *testing.T) {
	if Log == nil {
		t.Fatal("expected Log to be initialized, got nil")
	}
}

func TestInfoDoesNotPanic(t *testing.T) {
	Info("test info message", "key", "value")
}

func TestErrorDoesNotPanic(t *testing.T) {
	Error("test error message", "key", "value")
}

func TestWarnDoesNotPanic(t *testing.T) {
	Warn("test warn message", "key", "value")
}
