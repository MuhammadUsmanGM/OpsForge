package commands

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRunMonitorWithCount(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	err := runMonitor([]string{"-count", "2", "-interval", "1", srv.URL})
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
}

func TestRunMonitorMissingURL(t *testing.T) {
	err := runMonitor([]string{})
	if err == nil {
		t.Fatal("expected error for missing URL")
	}
}
