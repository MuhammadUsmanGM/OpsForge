package commands

import (
	"net/http"
	"net/http/httptest"
	"testing"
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
