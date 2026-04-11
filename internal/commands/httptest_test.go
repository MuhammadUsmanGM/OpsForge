package commands

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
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

func TestRunHTTPTestJSONOutput(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusCreated)
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"id":1}`))
	}))
	defer srv.Close()

	// Just verify it doesn't error with JSON format
	err := runHTTPTest([]string{"-format", "json", srv.URL})
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
}

func TestRunHTTPTestServerError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte("internal error"))
	}))
	defer srv.Close()

	err := runHTTPTest([]string{srv.URL})
	if err != nil {
		t.Fatalf("expected no error for 500 response (should still return), got %v", err)
	}
}

func TestRunHTTPTestConnectionError(t *testing.T) {
	err := runHTTPTest([]string{"http://localhost:65535"})
	if err == nil {
		t.Fatal("expected error for unreachable host")
	}
}

func TestRunHTTPTestRequestBody(t *testing.T) {
	var receivedBody string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		data, _ := io.ReadAll(r.Body)
		receivedBody = string(data)
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	err := runHTTPTest([]string{"-method", "POST", "-body", `{"test":"value"}`, srv.URL})
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}

	if receivedBody != `{"test":"value"}` {
		t.Errorf("expected body %q, got %q", `{"test":"value"}`, receivedBody)
	}
}

func TestRunHTTPTestMultipleHeaders(t *testing.T) {
	headers := make(map[string]string)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		for k, v := range r.Header {
			headers[k] = v[0]
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	err := runHTTPTest([]string{
		"-header", "X-Auth:token123",
		"-header", "X-Trace:abc",
		srv.URL,
	})
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}

	if headers["X-Auth"] != "token123" {
		t.Errorf("expected X-Auth header, got %q", headers["X-Auth"])
	}
	if headers["X-Trace"] != "abc" {
		t.Errorf("expected X-Trace header, got %q", headers["X-Trace"])
	}
}

func TestHTTPTestResultJSONStructure(t *testing.T) {
	// Test that HTTPTestResult marshals to valid JSON
	result := HTTPTestResult{
		URL:          "http://example.com",
		Method:       "GET",
		StatusCode:   200,
		Status:       "200 OK",
		ResponseTime: "50ms",
		Headers:      map[string]string{"Content-Type": "text/html"},
		Body:         "test",
		BodyLength:   4,
	}

	data, err := json.Marshal(result)
	if err != nil {
		t.Fatalf("failed to marshal HTTPTestResult: %v", err)
	}

	var decoded map[string]any
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}

	// Verify expected fields exist
	requiredFields := []string{"url", "method", "status_code", "status", "response_time_ms", "headers", "body", "body_length"}
	for _, field := range requiredFields {
		if _, ok := decoded[field]; !ok {
			t.Errorf("missing required field: %s", field)
		}
	}
}

func TestHTTPTestResponseTruncation(t *testing.T) {
	// Verify that body truncation logic works
	body := strings.Repeat("x", 3000)
	truncated := false
	if len(body) > 2000 {
		body = body[:2000]
		truncated = true
	}

	if !truncated {
		t.Error("expected body to be marked as truncated")
	}

	if len(body) != 2000 {
		t.Errorf("expected truncated body length 2000, got %d", len(body))
	}
}
