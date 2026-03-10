package commands

import (
	"fmt"
	"net"
	"testing"
)

func TestParsePortRangeValid(t *testing.T) {
	start, end, err := parsePortRange("80-443")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if start != 80 || end != 443 {
		t.Fatalf("expected 80-443, got %d-%d", start, end)
	}
}

func TestParsePortRangeSinglePort(t *testing.T) {
	start, end, err := parsePortRange("8080-8080")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if start != 8080 || end != 8080 {
		t.Fatalf("expected 8080-8080, got %d-%d", start, end)
	}
}

func TestParsePortRangeInvalidFormat(t *testing.T) {
	_, _, err := parsePortRange("8080")
	if err == nil {
		t.Fatal("expected error for missing dash")
	}
}

func TestParsePortRangeOutOfBounds(t *testing.T) {
	_, _, err := parsePortRange("0-1024")
	if err == nil {
		t.Fatal("expected error for port 0")
	}

	_, _, err = parsePortRange("1-70000")
	if err == nil {
		t.Fatal("expected error for port > 65535")
	}
}

func TestParsePortRangeReversed(t *testing.T) {
	_, _, err := parsePortRange("443-80")
	if err == nil {
		t.Fatal("expected error for reversed range")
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
