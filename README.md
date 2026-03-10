# DevTool

**A fast, zero-dependency CLI toolkit for DevOps engineers, built entirely with Go's standard library.**

---

## Features

- **Zero external dependencies** -- built exclusively on Go's standard library
- **Go concurrency** -- goroutines, channels, and worker pools for parallel operations
- **Modular architecture** -- self-registering commands via `init()` pattern
- **Structured logging** -- powered by `log/slog` with leveled, key-value output

---

## Quick Start

```bash
go build -o devtool .
./devtool --help
```

```
devtool - DevOps CLI Toolkit

Usage: devtool <command> [arguments]

Commands:
  http-test       Send an HTTP request and inspect the response
  load-test       Run HTTP load tests against a URL
  monitor         Continuously monitor a website's availability
  port-scan       Scan TCP ports on a host
  version         Show version information

Use "devtool <command> --help" for more information about a command.
```

---

## Commands

### `http-test`

Send an HTTP request and inspect the response with headers, status, and timing.

**Flags:**

| Flag | Default | Description |
|------|---------|-------------|
| `-method` | `GET` | HTTP method |
| `-body` | | Request body |
| `-header` | | Header in `Key:Value` format (repeatable) |
| `-timeout` | `10` | Timeout in seconds |

**Example:**

```bash
devtool http-test -method POST \
  -header "Content-Type:application/json" \
  -header "Authorization:Bearer tok_abc123" \
  -body '{"name":"test"}' \
  https://api.example.com/users
```

```
Status:        201 Created
Response Time: 142ms

Response Headers:
  Content-Type: application/json; charset=utf-8
  X-Request-Id: a1b2c3d4-e5f6-7890

Body:
{"id":42,"name":"test","created_at":"2026-03-10T12:00:00Z"}
```

---

### `port-scan`

Scan TCP ports on a target host using concurrent goroutines with a configurable worker pool.

**Flags:**

| Flag | Default | Description |
|------|---------|-------------|
| `-ports` | `1-1024` | Port range (e.g. `80-443`) |
| `-timeout` | `500` | Connection timeout in milliseconds |
| `-concurrency` | `100` | Number of concurrent scans |

**Example:**

```bash
devtool port-scan -ports 20-1000 -concurrency 200 192.168.1.1
```

```
Scanning 192.168.1.1 ports 20-1000 ...

Scanning... 981/981 ports completed
PORT     SERVICE
22       SSH
80       HTTP
443      HTTPS
3306     MySQL

4 open port(s) found.
```

---

### `monitor`

Continuously monitor a website's availability with periodic HTTP checks. Runs until interrupted or a fixed count is reached.

**Flags:**

| Flag | Default | Description |
|------|---------|-------------|
| `-interval` | `5` | Check interval in seconds |
| `-count` | `0` | Number of checks (`0` = infinite) |
| `-timeout` | `10` | HTTP timeout in seconds |

**Example:**

```bash
devtool monitor -interval 10 -count 5 https://example.com
```

```
Monitoring https://example.com every 10s (Ctrl+C to stop)

TIMESTAMP                 STATUS       RESPONSE TIME
2026-03-10 14:00:00       200          48ms
2026-03-10 14:00:10       200          52ms
2026-03-10 14:00:20       200          45ms
2026-03-10 14:00:30       200          61ms
2026-03-10 14:00:40       200          49ms
```

---

### `load-test`

Simulate concurrent HTTP traffic using a worker pool and report latency percentiles.

**Flags:**

| Flag | Default | Description |
|------|---------|-------------|
| `-n` | `100` | Total number of requests |
| `-c` | `10` | Number of concurrent workers |
| `-method` | `GET` | HTTP method |
| `-timeout` | `10` | Request timeout in seconds |

**Example:**

```bash
devtool load-test -n 500 -c 50 https://example.com
```

```
--- Load Test Results ---
Total requests:    500
Successful:        498
Failed:            2
Total time:        3.214s
Requests/sec:      155.57

Response Times:
  Min:    12ms
  Max:    892ms
  Avg:    64ms
  Median: 51ms
  P95:    189ms
  P99:    412ms

Status Code Distribution:
  [200] 498 responses
```

---

### `version`

Display build version, Go runtime, and platform information.

**Example:**

```bash
devtool version
```

```
devtool v1.0.0
Go:      go1.23.0
OS/Arch: linux/amd64
Built:   2026-03-10T12:00:00Z
```

---

## Project Structure

```
.
├── main.go                         # Entrypoint -- imports commands, calls Execute
├── cmd/
│   └── root.go                     # Command registry, dispatcher, and help output
└── internal/
    ├── commands/
    │   ├── httptest.go              # http-test command
    │   ├── portscan.go             # port-scan command (concurrent TCP scanner)
    │   ├── monitor.go              # monitor command (periodic health checks)
    │   ├── loadtest.go             # load-test command (worker pool + percentiles)
    │   └── version.go              # version command (ldflags-injected metadata)
    └── logger/
        └── logger.go               # Structured logging wrapper around log/slog
```

---

## Architecture

**Command registration:** Each command file uses an `init()` function to call `cmd.Register()`, passing a `Command` struct with its name, description, and run function. The main package imports the commands package with a blank identifier (`_ "devtool/internal/commands"`), triggering registration at startup. This makes adding new commands a single-file operation with zero boilerplate in `main.go`.

**Concurrency model:** CPU-bound and I/O-bound work is parallelized using goroutines with bounded concurrency. `port-scan` uses a semaphore channel to limit active connections. `load-test` uses a fixed worker pool consuming jobs from a shared channel. Both collect results via channels and `sync.WaitGroup` for clean shutdown.

---

## Building

**Standard build:**

```bash
go build -o devtool .
```

**With version metadata injected at build time:**

```bash
go build -ldflags "-X devtool/internal/commands.Version=1.0.0 -X devtool/internal/commands.BuildTime=$(date -u +%Y-%m-%dT%H:%M:%SZ)" -o devtool .
```

---

## Running Tests

```bash
go test ./...
```

---

## Tech Stack

- **Go** -- compiled, statically typed
- **Standard library only** -- `net/http`, `net`, `flag`, `sync`, `time`
- **`log/slog`** -- structured, leveled logging (Go 1.21+)
- **Goroutines & channels** -- bounded concurrency via semaphores and worker pools

---

## License

MIT
