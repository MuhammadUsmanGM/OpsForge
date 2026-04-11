package commands

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"net"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/MuhammadUsmanGM/OpsForge/cmd"
	"github.com/MuhammadUsmanGM/OpsForge/internal/config"
	"github.com/MuhammadUsmanGM/OpsForge/internal/formatter"
	"github.com/MuhammadUsmanGM/OpsForge/internal/terminal"
)

func init() {
	cmd.Register(&cmd.Command{
		Name:        "docker-health",
		Description: "Check Docker daemon health and container status",
		Usage:       "devtool docker-health [flags]",
		Run:         runDockerHealth,
	})
}

// DockerInfo holds Docker daemon information.
type DockerInfo struct {
	Healthy       bool              `json:"healthy"`
	DaemonVersion string            `json:"daemon_version"`
	APIVersion    string            `json:"api_version"`
	OS            string            `json:"os"`
	Arch          string            `json:"arch"`
	Containers    ContainerSummary  `json:"containers"`
	Images        int               `json:"images"`
	MemoryLimit   bool              `json:"memory_limit"`
	SwapLimit     bool              `json:"swap_limit"`
	CPUCFSPeriod  bool              `json:"cpu_cfs_period"`
	ResponseTime  string            `json:"response_time_ms"`
	Endpoint      string            `json:"endpoint"`
}

// ContainerSummary holds container counts.
type ContainerSummary struct {
	Total   int `json:"total"`
	Running int `json:"running"`
	Paused  int `json:"paused"`
	Stopped int `json:"stopped"`
}

func runDockerHealth(args []string) error {
	cfg, _ := config.Load()

	fs := flag.NewFlagSet("docker-health", flag.ContinueOnError)
	endpoint := fs.String("socket", "", "Docker socket path (default: /var/run/docker.sock or npipe://./pipe/docker_engine)")
	format := fs.String("format", cfg.OutputFormat, "Output format: table, json, yaml")
	timeout := fs.Int("timeout", int(cfg.HTTPTimeout.Seconds()), "Request timeout in seconds")

	if err := fs.Parse(args); err != nil {
		return err
	}

	terminal.Header("Docker Health Check")

	// Determine socket
	socketPath := *endpoint
	if socketPath == "" {
		if osPathExists("/var/run/docker.sock") {
			socketPath = "/var/run/docker.sock"
		} else if osPathExists(`\\.\pipe\docker_engine`) {
			socketPath = `\\.\pipe\docker_engine`
		} else {
			// Try HTTP TCP endpoint as fallback
			return checkDockerHTTP(format, timeout)
		}
	}

	start := time.Now()

	// Create HTTP client using unix socket or npipe
	client, err := createDockerClient(socketPath, time.Duration(*timeout)*time.Second)
	if err != nil {
		return fmt.Errorf("failed to connect to Docker: %w", err)
	}

	// Fetch daemon info
	resp, err := client.Get("http://docker/_ping")
	if err != nil {
		return fmt.Errorf("Docker daemon not reachable: %w", err)
	}
	defer resp.Body.Close()

	pingTime := time.Since(start)

	// Check if daemon is healthy
	healthy := resp.Header.Get("Cache-Control") == "no-cache, no-store, must-revalidate" ||
		resp.StatusCode == http.StatusOK

	// Fetch full info
	infoResp, err := client.Get("http://docker/info")
	if err != nil {
		return fmt.Errorf("failed to get Docker info: %w", err)
	}
	defer infoResp.Body.Close()

	var info map[string]any
	if err := json.NewDecoder(infoResp.Body).Decode(&info); err != nil {
		return fmt.Errorf("failed to parse Docker info: %w", err)
	}

	// Extract relevant fields
	dockerInfo := DockerInfo{
		Healthy:       healthy,
		DaemonVersion: getString(info, "ServerVersion", "unknown"),
		APIVersion:    getString(info, "ApiVersion", "unknown"),
		OS:            getString(info, "OperatingSystem", "unknown"),
		Arch:          getString(info, "Architecture", "unknown"),
		Endpoint:      socketPath,
		ResponseTime:  pingTime.Round(time.Millisecond).String(),
	}

	// Container counts
	if containers, ok := info["Containers"].(float64); ok {
		dockerInfo.Containers.Total = int(containers)
	}
	if running, ok := info["ContainersRunning"].(float64); ok {
		dockerInfo.Containers.Running = int(running)
	}
	if paused, ok := info["ContainersPaused"].(float64); ok {
		dockerInfo.Containers.Paused = int(paused)
	}
	if stopped, ok := info["ContainersStopped"].(float64); ok {
		dockerInfo.Containers.Stopped = int(stopped)
	}

	// Images
	if images, ok := info["Images"].(float64); ok {
		dockerInfo.Images = int(images)
	}

	// Security options
	if secOpts, ok := info["SecurityOptions"].([]any); ok {
		for _, opt := range secOpts {
			if s, ok := opt.(string); ok {
				if strings.Contains(s, "seccomp") {
					dockerInfo.MemoryLimit = true
				}
			}
		}
	}

	// Check limits
	dockerInfo.MemoryLimit = getBool(info, "MemoryLimit")
	dockerInfo.SwapLimit = getBool(info, "SwapLimitEnabled")
	dockerInfo.CPUCFSPeriod = getBool(info, "CPUCfsPeriod")

	// Output
	fmtFlag, err := formatter.ParseFormat(*format)
	if err != nil {
		return err
	}

	switch fmtFlag {
	case formatter.FormatJSON:
		return formatter.Output(os.Stdout, dockerInfo, formatter.FormatJSON)
	case formatter.FormatYAML:
		return formatter.Output(os.Stdout, dockerInfo, formatter.FormatYAML)
	default:
		printDockerHealth(dockerInfo)
	}

	return nil
}

func checkDockerHTTP(format *string, timeout *int) error {
	// Try localhost HTTP endpoint (sometimes Docker exposes API on port 2375)
	client := &http.Client{Timeout: time.Duration(*timeout) * time.Second}
	start := time.Now()
	resp, err := client.Get("http://localhost:2375/_ping")
	if err != nil {
		return fmt.Errorf("Docker daemon not reachable via socket or localhost:2375\nEnsure Docker Desktop is running")
	}
	defer resp.Body.Close()

	dockerInfo := DockerInfo{
		Healthy:      resp.StatusCode == http.StatusOK,
		Endpoint:     "http://localhost:2375",
		ResponseTime: time.Since(start).Round(time.Millisecond).String(),
	}

	fmtFlag, _ := formatter.ParseFormat(*format)
	if fmtFlag == formatter.FormatJSON {
		return formatter.Output(os.Stdout, dockerInfo, formatter.FormatJSON)
	}

	printDockerHealth(dockerInfo)
	return nil
}

func printDockerHealth(info DockerInfo) {
	// Health status
	if info.Healthy {
		fmt.Printf("  Status:       %s\n", terminal.Success("● Healthy"))
	} else {
		fmt.Printf("  Status:       %s\n", terminal.Error("● Unhealthy"))
	}
	fmt.Printf("  Endpoint:     %s\n", info.Endpoint)
	fmt.Printf("  Ping Time:    %s\n", info.ResponseTime)
	fmt.Println()

	// Version info
	fmt.Printf("  Version:      %s\n", terminal.Bold(info.DaemonVersion))
	fmt.Printf("  API Version:  %s\n", info.APIVersion)
	fmt.Printf("  OS:           %s\n", info.OS)
	fmt.Printf("  Architecture: %s\n", info.Arch)
	fmt.Println()

	// Containers
	fmt.Println(terminal.Bold("Containers:"))
	fmt.Printf("  Running:  %s\n", terminal.Success(fmt.Sprintf("%d", info.Containers.Running)))
	fmt.Printf("  Paused:   %s\n", terminal.Warning(fmt.Sprintf("%d", info.Containers.Paused)))
	fmt.Printf("  Stopped:  %s\n", terminal.Dim(fmt.Sprintf("%d", info.Containers.Stopped)))
	fmt.Printf("  Total:    %d\n", info.Containers.Total)
	fmt.Println()

	// Images
	fmt.Printf("  Images:     %d\n", info.Images)
	fmt.Println()

	// Features
	terminal.Separator()
	fmt.Println(terminal.Bold("Features:"))
	fmt.Printf("  Memory Limit:    %s\n", featureStatus(info.MemoryLimit))
	fmt.Printf("  Swap Limit:      %s\n", featureStatus(info.SwapLimit))
	fmt.Printf("  CPU CFS Period:  %s\n", featureStatus(info.CPUCFSPeriod))
}

func featureStatus(enabled bool) string {
	if enabled {
		return terminal.Success("enabled")
	}
	return terminal.Warning("disabled")
}

func getString(m map[string]any, key, fallback string) string {
	if v, ok := m[key]; ok {
		if s, ok := v.(string); ok {
			return s
		}
	}
	return fallback
}

func getBool(m map[string]any, key string) bool {
	if v, ok := m[key]; ok {
		if b, ok := v.(bool); ok {
			return b
		}
	}
	return false
}

func osPathExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func createDockerClient(socketPath string, timeout time.Duration) (*http.Client, error) {
	transport := &http.Transport{
		DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
			return net.DialTimeout("unix", socketPath, timeout)
		},
		DisableCompression: true,
	}

	return &http.Client{
		Transport: transport,
		Timeout:   timeout,
	}, nil
}
