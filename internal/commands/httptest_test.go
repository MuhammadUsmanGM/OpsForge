package commands

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRunHTTPTestValidURL(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("ok"))
	}))
	defer srv.Close()

	err := runHTTPTest([]string{srv.URL})
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
}

func TestRunHTTPTestMissingURL(t *testing.T) {
	err := runHTTPTest([]string{})
	if err == nil {
		t.Fatal("expected error for missing URL")
	}
}

func TestRunHTTPTestCustomMethod(t *testing.T) {
	var gotMethod string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	err := runHTTPTest([]string{"-method", "POST", srv.URL})
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
	if gotMethod != "POST" {
		t.Fatalf("expected method POST, got %s", gotMethod)
	}
}

func TestRunHTTPTestValidHeader(t *testing.T) {
	var gotHeader string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotHeader = r.Header.Get("X-Custom")
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	err := runHTTPTest([]string{"-header", "X-Custom:myvalue", srv.URL})
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
	if gotHeader != "myvalue" {
		t.Fatalf("expected header value 'myvalue', got %q", gotHeader)
	}
}

func TestRunHTTPTestInvalidHeader(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	err := runHTTPTest([]string{"-header", "badheader", srv.URL})
	if err == nil {
		t.Fatal("expected error for invalid header format")
	}
}
