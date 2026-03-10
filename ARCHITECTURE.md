# DevTool CLI Architecture

## Overview
A modular Go CLI toolkit providing DevOps utilities. Standard library only, no external dependencies.

## Directory Structure
```
devtool/
├── main.go                  # Entry point - delegates to cmd/
├── cmd/
│   └── root.go              # Command registry, dispatch, help system
├── internal/
│   ├── commands/
│   │   ├── httptest.go      # HTTP testing (GET/POST, headers, latency)
│   │   ├── portscan.go      # Concurrent TCP port scanner
│   │   ├── monitor.go       # Website uptime monitoring
│   │   └── loadtest.go      # HTTP load testing with concurrency
│   └── logger/
│       └── logger.go        # Structured logging via log/slog
├── go.mod
└── ARCHITECTURE.md
```

## Command Design
Each command implements: `func Run(args []string) error`

Commands are registered in cmd/root.go as a map[string]Command.
Dispatch is via os.Args[1] lookup.

## Data Flow
1. main.go → cmd.Execute()
2. cmd/root.go parses os.Args, finds command, calls Run(args[2:])
3. Each command handles its own flag parsing via flag.NewFlagSet
4. Logger is initialized once, available globally via logger package
