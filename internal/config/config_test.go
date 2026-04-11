package config

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestDefaultConfig(t *testing.T) {
	cfg := DefaultConfig()

	if cfg.HTTPTimeout != 10*time.Second {
		t.Errorf("expected HTTPTimeout 10s, got %v", cfg.HTTPTimeout)
	}

	if cfg.HTTPMethod != "GET" {
		t.Errorf("expected HTTPMethod GET, got %q", cfg.HTTPMethod)
	}

	if cfg.PortScanConcurrency != 100 {
		t.Errorf("expected PortScanConcurrency 100, got %d", cfg.PortScanConcurrency)
	}

	if cfg.LoadTestRequests != 100 {
		t.Errorf("expected LoadTestRequests 100, got %d", cfg.LoadTestRequests)
	}

	if cfg.OutputFormat != "table" {
		t.Errorf("expected OutputFormat 'table', got %q", cfg.OutputFormat)
	}
}

func TestConfigSaveAndLoad(t *testing.T) {
	// Create temp directory
	tmpDir, err := os.MkdirTemp("", "devtool-config-test")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	// Override config path
	testConfigPath := filepath.Join(tmpDir, "config.json")

	cfg := DefaultConfig()
	cfg.HTTPMethod = "POST"
	cfg.HTTPTimeout = 30 * time.Second

	// Save to temp location
	data, err := cfg.MarshalJSON()
	if err != nil {
		t.Fatalf("failed to marshal: %v", err)
	}

	if err := os.WriteFile(testConfigPath, data, 0644); err != nil {
		t.Fatalf("failed to write config: %v", err)
	}

	// Load it back
	loadedData, err := os.ReadFile(testConfigPath)
	if err != nil {
		t.Fatalf("failed to read config: %v", err)
	}

	var loaded Config
	if err := loaded.UnmarshalJSON(loadedData); err != nil {
		t.Fatalf("failed to unmarshal: %v", err)
	}

	if loaded.HTTPMethod != "POST" {
		t.Errorf("expected HTTPMethod POST, got %q", loaded.HTTPMethod)
	}

	if loaded.HTTPTimeout != 30*time.Second {
		t.Errorf("expected HTTPTimeout 30s, got %v", loaded.HTTPTimeout)
	}
}

func TestConfigJSONRoundTrip(t *testing.T) {
	original := DefaultConfig()
	original.HTTPHeaders = []string{"Authorization: Bearer token", "X-Custom: value"}
	original.DNSServers = []string{"8.8.8.8", "1.1.1.1"}

	data, err := original.MarshalJSON()
	if err != nil {
		t.Fatalf("failed to marshal: %v", err)
	}

	var decoded Config
	if err := decoded.UnmarshalJSON(data); err != nil {
		t.Fatalf("failed to unmarshal: %v", err)
	}

	if decoded.HTTPMethod != original.HTTPMethod {
		t.Errorf("HTTPMethod mismatch: expected %q, got %q", original.HTTPMethod, decoded.HTTPMethod)
	}

	if decoded.PortScanConcurrency != original.PortScanConcurrency {
		t.Errorf("PortScanConcurrency mismatch: expected %d, got %d", original.PortScanConcurrency, decoded.PortScanConcurrency)
	}

	if len(decoded.HTTPHeaders) != len(original.HTTPHeaders) {
		t.Errorf("HTTPHeaders length mismatch: expected %d, got %d", len(original.HTTPHeaders), len(decoded.HTTPHeaders))
	}
}

func TestConfigPath(t *testing.T) {
	// This test is environment-dependent, so we just check it doesn't error
	path, err := ConfigPath()
	if err != nil {
		t.Fatalf("ConfigPath returned error: %v", err)
	}

	if path == "" {
		t.Error("expected non-empty config path")
	}
}

func TestLoadNonExistentConfig(t *testing.T) {
	// Should return defaults without error
	cfg, err := Load()
	if err != nil {
		// Error is acceptable if no config file exists
		t.Logf("Load returned error (expected if no config): %v", err)
	}

	// Should still get valid defaults
	if cfg.HTTPTimeout == 0 {
		t.Error("expected non-zero HTTPTimeout")
	}
}

func TestConfigQuietMode(t *testing.T) {
	cfg := DefaultConfig()
	if cfg.QuietMode {
		t.Error("expected QuietMode to be false by default")
	}

	cfg.QuietMode = true
	if !cfg.QuietMode {
		t.Error("expected QuietMode to be true after setting")
	}
}

func TestConfigCertMinDays(t *testing.T) {
	cfg := DefaultConfig()
	if cfg.CertMinDaysBeforeExpiry != 30 {
		t.Errorf("expected CertMinDaysBeforeExpiry 30, got %d", cfg.CertMinDaysBeforeExpiry)
	}
}

func TestConfigDNSServers(t *testing.T) {
	cfg := DefaultConfig()
	if cfg.DNSTimeout != 5*time.Second {
		t.Errorf("expected DNSTimeout 5s, got %v", cfg.DNSTimeout)
	}
}
