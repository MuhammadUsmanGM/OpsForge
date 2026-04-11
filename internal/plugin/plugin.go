package plugin

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

// Plugin represents an external command plugin.
type Plugin struct {
	Name        string
	Path        string
	Description string
	Version     string
}

// DiscoverPlugins searches for plugins in PATH and standard locations.
// Plugins are executables named "devtool-<command>" found in PATH.
func DiscoverPlugins() []Plugin {
	var plugins []Plugin

	// Get PATH directories
	pathDirs := filepath.SplitList(os.Getenv("PATH"))

	// Add standard plugin locations
	if runtime.GOOS != "windows" {
		pathDirs = append(pathDirs, "/usr/local/lib/devtool/plugins")
		pathDirs = append(pathDirs, filepath.Join(os.Getenv("HOME"), ".local", "lib", "devtool", "plugins"))
	} else {
		appData := os.Getenv("LOCALAPPDATA")
		if appData == "" {
			appData = os.Getenv("USERPROFILE")
		}
		if appData != "" {
			pathDirs = append(pathDirs, filepath.Join(appData, "devtool", "plugins"))
		}
	}

	// Search for devtool-* executables
	for _, dir := range pathDirs {
		if dir == "" {
			continue
		}

		entries, err := os.ReadDir(dir)
		if err != nil {
			continue
		}

		for _, entry := range entries {
			name := entry.Name()
			if !strings.HasPrefix(name, "devtool-") {
				continue
			}

			// Skip if not executable
			info, err := entry.Info()
			if err != nil {
				continue
			}
			if info.Mode()&0111 == 0 && runtime.GOOS != "windows" {
				continue
			}

			// Extract command name
			cmdName := strings.TrimPrefix(name, "devtool-")
			if runtime.GOOS == "windows" {
				cmdName = strings.TrimSuffix(cmdName, ".exe")
			}

			pluginPath := filepath.Join(dir, name)

			// Try to get version/description
			description := "External plugin"
			version := "unknown"

			// Try running with --version flag
			cmd := exec.Command(pluginPath, "--version")
			cmd.Env = append(os.Environ(), "DEVTOOL_PLUGIN_MODE=true")
			if output, err := cmd.Output(); err == nil {
				lines := strings.Split(strings.TrimSpace(string(output)), "\n")
				if len(lines) > 0 {
					description = lines[0]
				}
				if len(lines) > 1 {
					version = lines[1]
				}
			}

			plugins = append(plugins, Plugin{
				Name:        cmdName,
				Path:        pluginPath,
				Description: description,
				Version:     version,
			})
		}
	}

	return plugins
}

// ExecutePlugin runs a plugin with the given arguments.
func ExecutePlugin(plugin Plugin, args []string) error {
	cmd := exec.Command(plugin.Path, args...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Env = append(os.Environ(), "DEVTOOL_PLUGIN=true")
	return cmd.Run()
}

// ListPlugins returns a formatted list of discovered plugins.
func ListPlugins() string {
	plugins := DiscoverPlugins()
	if len(plugins) == 0 {
		return "No plugins found."
	}

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("Found %d plugin(s):\n\n", len(plugins)))
	sb.WriteString(fmt.Sprintf("%-20s %-10s %s\n", "NAME", "VERSION", "DESCRIPTION"))
	sb.WriteString(strings.Repeat("-", 60) + "\n")

	for _, p := range plugins {
		sb.WriteString(fmt.Sprintf("%-20s %-10s %s\n", p.Name, p.Version, p.Description))
	}

	return sb.String()
}

// IsPlugin checks if a command name corresponds to a discovered plugin.
func IsPlugin(name string) (Plugin, bool) {
	plugins := DiscoverPlugins()
	for _, p := range plugins {
		if p.Name == name {
			return p, true
		}
	}
	return Plugin{}, false
}
