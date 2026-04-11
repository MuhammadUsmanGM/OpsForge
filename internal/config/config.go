package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"time"
)

// Config holds user-configurable defaults for devtool commands.
type Config struct {
	// HTTP defaults
	HTTPTimeout   time.Duration `json:"http_timeout,omitempty"`
	HTTPMethod    string        `json:"http_method,omitempty"`
	HTTPHeaders   []string      `json:"http_headers,omitempty"`

	// Port scan defaults
	PortScanTimeout    time.Duration `json:"port_scan_timeout,omitempty"`
	PortScanConcurrency int          `json:"port_scan_concurrency,omitempty"`
	PortScanRange      string        `json:"port_scan_range,omitempty"`

	// Load test defaults
	LoadTestConcurrency int           `json:"load_test_concurrency,omitempty"`
	LoadTestRequests    int           `json:"load_test_requests,omitempty"`
	LoadTestMethod      string        `json:"load_test_method,omitempty"`
	LoadTestTimeout     time.Duration `json:"load_test_timeout,omitempty"`

	// Monitor defaults
	MonitorInterval time.Duration `json:"monitor_interval,omitempty"`
	MonitorCount    int           `json:"monitor_count,omitempty"`
	MonitorTimeout  time.Duration `json:"monitor_timeout,omitempty"`

	// Output defaults
	OutputFormat string `json:"output_format,omitempty"`
	QuietMode    bool   `json:"quiet,omitempty"`

	// Cert check defaults
	CertMinDaysBeforeExpiry int `json:"cert_min_days_before_expiry,omitempty"`

	// DNS defaults
	DNSServers []string `json:"dns_servers,omitempty"`
	DNSTimeout time.Duration `json:"dns_timeout,omitempty"`
}

// DefaultConfig returns a config with sensible defaults.
func DefaultConfig() Config {
	return Config{
		HTTPTimeout:             10 * time.Second,
		HTTPMethod:              "GET",
		PortScanTimeout:         500 * time.Millisecond,
		PortScanConcurrency:     100,
		PortScanRange:           "1-1024",
		LoadTestConcurrency:     10,
		LoadTestRequests:        100,
		LoadTestMethod:          "GET",
		LoadTestTimeout:         10 * time.Second,
		MonitorInterval:         5 * time.Second,
		MonitorCount:            0,
		MonitorTimeout:          10 * time.Second,
		OutputFormat:            "table",
		CertMinDaysBeforeExpiry: 30,
		DNSTimeout:              5 * time.Second,
	}
}

// Load reads config from file, falling back to defaults.
func Load() (Config, error) {
	cfg := DefaultConfig()

	configPath, err := ConfigPath()
	if err != nil {
		return cfg, nil // No config path, use defaults
	}

	data, err := os.ReadFile(configPath)
	if err != nil {
		if os.IsNotExist(err) {
			return cfg, nil
		}
		return cfg, fmt.Errorf("reading config: %w", err)
	}

	// Parse JSON
	if err := cfg.UnmarshalJSON(data); err != nil {
		return cfg, fmt.Errorf("parsing config %s: %w", configPath, err)
	}

	return cfg, nil
}

// Save writes the config to file.
func (c Config) Save() error {
	configPath, err := ConfigPath()
	if err != nil {
		return err
	}

	// Ensure directory exists
	dir := filepath.Dir(configPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("creating config dir: %w", err)
	}

	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return fmt.Errorf("marshaling config: %w", err)
	}

	if err := os.WriteFile(configPath, data, 0644); err != nil {
		return fmt.Errorf("writing config: %w", err)
	}

	return nil
}

// ConfigPath returns the platform-specific config path.
// $HOME/.config/devtool/config.json on Linux/macOS
// %APPDATA%\devtool\config.json on Windows
func ConfigPath() (string, error) {
	if runtime.GOOS == "windows" {
		appData := os.Getenv("APPDATA")
		if appData == "" {
			home, err := os.UserHomeDir()
			if err != nil {
				return "", err
			}
			appData = home
		}
		return filepath.Join(appData, "devtool", "config.json"), nil
	}

	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}

	// Check XDG_CONFIG_HOME first
	xdgConfig := os.Getenv("XDG_CONFIG_HOME")
	if xdgConfig == "" {
		xdgConfig = filepath.Join(home, ".config")
	}

	return filepath.Join(xdgConfig, "devtool", "config.json"), nil
}

// GenerateDefault creates a default config file if one doesn't exist.
func GenerateDefault() (string, error) {
	configPath, err := ConfigPath()
	if err != nil {
		return "", err
	}

	if _, err := os.Stat(configPath); err == nil {
		return configPath, nil // Already exists
	}

	cfg := DefaultConfig()
	if err := cfg.Save(); err != nil {
		return "", err
	}

	return configPath, nil
}

// MarshalJSON implements json.Marshaler.
func (c Config) MarshalJSON() ([]byte, error) {
	type Alias Config
	return json.Marshal(&struct {
		HTTPTimeout             string `json:"http_timeout,omitempty"`
		PortScanTimeout         string `json:"port_scan_timeout,omitempty"`
		LoadTestTimeout         string `json:"load_test_timeout,omitempty"`
		MonitorInterval         string `json:"monitor_interval,omitempty"`
		MonitorTimeout          string `json:"monitor_timeout,omitempty"`
		DNSTimeout              string `json:"dns_timeout,omitempty"`
		Alias
	}{
		HTTPTimeout:     c.HTTPTimeout.String(),
		PortScanTimeout: c.PortScanTimeout.String(),
		LoadTestTimeout: c.LoadTestTimeout.String(),
		MonitorInterval: c.MonitorInterval.String(),
		MonitorTimeout:  c.MonitorTimeout.String(),
		DNSTimeout:      c.DNSTimeout.String(),
		Alias:           (Alias)(c),
	})
}

// UnmarshalJSON implements json.Unmarshaler.
func (c *Config) UnmarshalJSON(data []byte) error {
	type Alias Config
	aux := &struct {
		HTTPTimeout     string `json:"http_timeout,omitempty"`
		PortScanTimeout string `json:"port_scan_timeout,omitempty"`
		LoadTestTimeout string `json:"load_test_timeout,omitempty"`
		MonitorInterval string `json:"monitor_interval,omitempty"`
		MonitorTimeout  string `json:"monitor_timeout,omitempty"`
		DNSTimeout      string `json:"dns_timeout,omitempty"`
		*Alias
	}{
		Alias: (*Alias)(c),
	}

	if err := json.Unmarshal(data, &aux); err != nil {
		return err
	}

	// Parse durations from strings
	if aux.HTTPTimeout != "" {
		if d, err := time.ParseDuration(aux.HTTPTimeout); err == nil {
			c.HTTPTimeout = d
		}
	}
	if aux.PortScanTimeout != "" {
		if d, err := time.ParseDuration(aux.PortScanTimeout); err == nil {
			c.PortScanTimeout = d
		}
	}
	if aux.LoadTestTimeout != "" {
		if d, err := time.ParseDuration(aux.LoadTestTimeout); err == nil {
			c.LoadTestTimeout = d
		}
	}
	if aux.MonitorInterval != "" {
		if d, err := time.ParseDuration(aux.MonitorInterval); err == nil {
			c.MonitorInterval = d
		}
	}
	if aux.MonitorTimeout != "" {
		if d, err := time.ParseDuration(aux.MonitorTimeout); err == nil {
			c.MonitorTimeout = d
		}
	}
	if aux.DNSTimeout != "" {
		if d, err := time.ParseDuration(aux.DNSTimeout); err == nil {
			c.DNSTimeout = d
		}
	}

	return nil
}
