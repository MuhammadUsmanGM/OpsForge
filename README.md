# DevTool - DevOps CLI Toolkit

A fast, modular command-line toolkit for DevOps engineers built in Go.

## Installation

```bash
go build -o devtool .
```

Or install directly:

```bash
go install .
```

## Commands

### HTTP Test
Test HTTP endpoints with detailed response information.

```bash
devtool http-test https://api.example.com
devtool http-test -method POST -body '{"key":"value"}' -header "Content-Type:application/json" https://api.example.com
```

### Port Scan
Scan TCP ports on a target host concurrently.

```bash
devtool port-scan 192.168.1.1
devtool port-scan -ports 80-443 -concurrency 200 192.168.1.1
```

### Monitor
Monitor website availability with periodic checks.

```bash
devtool monitor https://example.com
devtool monitor -interval 10 -count 5 https://example.com
```

### Load Test
Simulate concurrent HTTP traffic and measure performance.

```bash
devtool load-test https://example.com
devtool load-test -n 500 -c 50 https://example.com
```

## Architecture

See [ARCHITECTURE.md](ARCHITECTURE.md) for design details.
