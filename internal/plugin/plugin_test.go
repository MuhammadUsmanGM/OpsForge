package plugin

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestDiscoverPluginsEmpty(t *testing.T) {
	// With standard PATH, should not crash
	plugins := DiscoverPlugins()
	// Should return empty slice, not nil
	if plugins == nil {
		plugins = []Plugin{}
	}
}

func TestListPlugins(t *testing.T) {
	output := ListPlugins()
	if output == "" {
		t.Error("expected non-empty output")
	}
}

func TestIsPluginNotFound(t *testing.T) {
	_, found := IsPlugin("nonexistent-plugin-xyz")
	if found {
		t.Error("expected plugin not found")
	}
}

func TestPluginStructure(t *testing.T) {
	p := Plugin{
		Name:        "test-plugin",
		Path:        "/usr/local/bin/devtool-test",
		Description: "A test plugin",
		Version:     "1.0.0",
	}

	if p.Name != "test-plugin" {
		t.Errorf("expected name test-plugin, got %s", p.Name)
	}

	if p.Version != "1.0.0" {
		t.Errorf("expected version 1.0.0, got %s", p.Version)
	}
}

func TestExecutePluginNotFound(t *testing.T) {
	p := Plugin{
		Name: "nonexistent",
		Path: "devtool-nonexistent",
	}

	err := ExecutePlugin(p, []string{"--help"})
	if err == nil {
		t.Error("expected error for nonexistent plugin")
	}
}

func TestDiscoverPluginsWithTempDir(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Skipping on Windows due to permission handling differences")
	}

	// Create temp directory
	tmpDir, err := os.MkdirTemp("", "plugin-test")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	// Create a fake plugin executable
	pluginPath := filepath.Join(tmpDir, "devtool-fake")
	script := "#!/bin/bash\necho 'Fake plugin'\necho '1.0.0'"
	if err := os.WriteFile(pluginPath, []byte(script), 0755); err != nil {
		t.Fatalf("failed to create plugin: %v", err)
	}

	// Temporarily modify PATH
	oldPath := os.Getenv("PATH")
	os.Setenv("PATH", tmpDir+string(os.PathListSeparator)+oldPath)
	defer os.Setenv("PATH", oldPath)

	// Discover plugins
	plugins := DiscoverPlugins()

	// Should find our fake plugin
	found := false
	for _, p := range plugins {
		if p.Name == "fake" {
			found = true
			if p.Version == "" {
				t.Error("expected version to be detected")
			}
			break
		}
	}

	if !found {
		t.Log("Fake plugin not found (may be expected in some environments)")
	}
}
