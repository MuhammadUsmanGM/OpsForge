package commands

import (
	"encoding/json"
	"fmt"
	"net"
	"testing"
)

func TestParsePortRangeValid(t *testing.T) {
	tests := []struct {
		name        string
		input       string
		wantStart   int
		wantEnd     int
		wantErr     bool
	}{
		{"standard range", "80-443", 80, 443, false},
		{"single port", "8080-8080", 8080, 8080, false},
		{"full range", "1-65535", 1, 65535, false},
		{"missing dash", "8080", 0, 0, true},
		{"invalid start", "abc-443", 0, 0, true},
		{"invalid end", "80-xyz", 0, 0, true},
		{"port zero", "0-1024", 0, 0, true},
		{"port > 65535", "1-70000", 0, 0, true},
		{"reversed range", "443-80", 0, 0, true},
		{"empty string", "", 0, 0, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			start, end, err := parsePortRange(tt.input)
			if tt.wantErr {
				if err == nil {
					t.Errorf("expected error for input %q, got nil", tt.input)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if start != tt.wantStart || end != tt.wantEnd {
				t.Errorf("expected %d-%d, got %d-%d", tt.wantStart, tt.wantEnd, start, end)
			}
		})
	}
}

func TestRunPortScanFindsOpenPort(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("failed to listen: %v", err)
	}
	defer ln.Close()

	port := ln.Addr().(*net.TCPAddr).Port
	portRange := fmt.Sprintf("%d-%d", port, port)

	err = runPortScan([]string{"-ports", portRange, "-timeout", "1000", "127.0.0.1"})
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
}

func TestRunPortScanMissingHost(t *testing.T) {
	err := runPortScan([]string{})
	if err == nil {
		t.Fatal("expected error for missing host")
	}
}

func TestRunPortScanJSONOutput(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("failed to listen: %v", err)
	}
	defer ln.Close()

	port := ln.Addr().(*net.TCPAddr).Port
	portRange := fmt.Sprintf("%d-%d", port, port)

	// Just verify it doesn't error with JSON format
	err = runPortScan([]string{
		"-ports", portRange,
		"-timeout", "1000",
		"-format", "json",
		"-quiet",
		"127.0.0.1",
	})

	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
}

func TestRunPortScanNoOpenPorts(t *testing.T) {
	// Use a port range that's unlikely to be open
	err := runPortScan([]string{
		"-ports", "60000-60010",
		"-timeout", "100",
		"-quiet",
		"127.0.0.1",
	})
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
}

func TestRunPortScanMultiplePorts(t *testing.T) {
	// Open two ports
	ln1, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("failed to listen: %v", err)
	}
	defer ln1.Close()

	ln2, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("failed to listen: %v", err)
	}
	defer ln2.Close()

	port1 := ln1.Addr().(*net.TCPAddr).Port
	port2 := ln2.Addr().(*net.TCPAddr).Port

	startPort := port1
	endPort := port2
	if port1 > port2 {
		startPort = port2
		endPort = port1
	}

	portRange := fmt.Sprintf("%d-%d", startPort, endPort)

	err = runPortScan([]string{
		"-ports", portRange,
		"-timeout", "1000",
		"-quiet",
		"127.0.0.1",
	})

	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
}

func TestPortScanResultStructure(t *testing.T) {
	result := PortScanResult{
		Host:         "example.com",
		PortRange:    "1-100",
		TotalScanned: 100,
		ScanTime:     "500ms",
		OpenPorts: []PortService{
			{Port: 80, Service: "HTTP"},
			{Port: 443, Service: "HTTPS"},
		},
	}

	data, err := json.Marshal(result)
	if err != nil {
		t.Fatalf("failed to marshal: %v", err)
	}

	var decoded map[string]any
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}

	requiredFields := []string{"host", "port_range", "open_ports", "total_scanned", "scan_time_ms"}
	for _, field := range requiredFields {
		if _, ok := decoded[field]; !ok {
			t.Errorf("missing field: %s", field)
		}
	}
}
