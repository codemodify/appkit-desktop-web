package pkg

import (
	"bytes"
	"strings"
	"testing"
)

func TestParseCLIConfig(t *testing.T) {
	cfg, renderer, inProcess, err := ParseCLIConfig([]string{
		"appkit-desktop-web",
		"--url", "https://example.com",
		"--renderer", "thin",
		"--title", "Example",
		"--width", "800",
		"--tray",
		"--minimize-to-tray",
	})
	if err != nil {
		t.Fatalf("ParseCLIConfig() error = %v", err)
	}
	if renderer != RendererThin {
		t.Fatalf("renderer = %q, want thin", renderer)
	}
	if inProcess {
		t.Fatal("inProcess = true, want false")
	}
	if cfg.URL != "https://example.com" {
		t.Fatalf("URL = %q", cfg.URL)
	}
	if cfg.Title != "Example" {
		t.Fatalf("Title = %q", cfg.Title)
	}
	if cfg.Width != 800 {
		t.Fatalf("Width = %d", cfg.Width)
	}
	if !cfg.Tray {
		t.Fatal("Tray = false, want true")
	}
	minimize, _ := cfg.TrayBehavior()
	if !minimize {
		t.Fatal("MinimizeToTray = false, want true")
	}
}

func TestParseCLIConfigUseGPUDefault(t *testing.T) {
	cfg, _, _, err := ParseCLIConfig([]string{
		"appkit-desktop-web",
		"--url", "https://example.com",
	})
	if err != nil {
		t.Fatalf("ParseCLIConfig() error = %v", err)
	}
	if !cfg.GPUModeEnabled() {
		t.Fatal("GPUModeEnabled() = false, want true")
	}
}

func TestParseCLIConfigUseGPUDisabled(t *testing.T) {
	cfg, _, _, err := ParseCLIConfig([]string{
		"appkit-desktop-web",
		"--url", "https://example.com",
		"--use-gpu=false",
	})
	if err != nil {
		t.Fatalf("ParseCLIConfig() error = %v", err)
	}
	if cfg.GPUModeEnabled() {
		t.Fatal("GPUModeEnabled() = true, want false")
	}
}

func TestParseCLIConfigDefaultRenderer(t *testing.T) {
	_, renderer, _, err := ParseCLIConfig([]string{
		"appkit-desktop-web",
		"--url", "https://example.com",
	})
	if err != nil {
		t.Fatalf("ParseCLIConfig() error = %v", err)
	}
	if renderer != RendererThin {
		t.Fatalf("renderer = %q, want thin", renderer)
	}
}

func TestParseCLIConfigFatRenderer(t *testing.T) {
	_, renderer, _, err := ParseCLIConfig([]string{
		"appkit-desktop-web",
		"--url", "https://example.com",
		"--renderer", "fat",
	})
	if err != nil {
		t.Fatalf("ParseCLIConfig() error = %v", err)
	}
	if renderer != RendererFat {
		t.Fatalf("renderer = %q, want fat", renderer)
	}
}

func TestParseCLIConfigRequiresURL(t *testing.T) {
	_, _, _, err := ParseCLIConfig([]string{"appkit-desktop-web"})
	if err == nil {
		t.Fatal("ParseCLIConfig() expected usage error")
	}
}

func TestParseCLIConfigRejectsPositionalURL(t *testing.T) {
	_, _, _, err := ParseCLIConfig([]string{
		"appkit-desktop-web",
		"https://example.com",
	})
	if err == nil {
		t.Fatal("ParseCLIConfig() expected error for positional URL")
	}
	if !strings.Contains(err.Error(), "--url") {
		t.Fatalf("error = %v, want mention of --url", err)
	}
}

func TestRunCLIWorkerUsage(t *testing.T) {
	code := RunCLI([]string{"appkit-desktop-web", WorkerFlag})
	if code != 2 {
		t.Fatalf("RunCLI(worker) = %d, want 2", code)
	}
}

func TestPrintCLIUsage(t *testing.T) {
	var buf bytes.Buffer
	printCLIUsage("appkit-desktop-web", &buf)
	if !strings.Contains(buf.String(), "Usage: appkit-desktop-web") {
		t.Fatalf("usage missing: %q", buf.String())
	}
	if !strings.Contains(buf.String(), "-url") {
		t.Fatalf("usage missing url flag: %q", buf.String())
	}
	if !strings.Contains(buf.String(), "-renderer") {
		t.Fatalf("usage missing renderer flag: %q", buf.String())
	}
	if !strings.Contains(buf.String(), "-data-folder") {
		t.Fatalf("usage missing data-folder flag: %q", buf.String())
	}
}

func TestParseCLIConfigDataFolder(t *testing.T) {
	cfg, _, _, err := ParseCLIConfig([]string{
		"appkit-desktop-web",
		"--url", "https://example.com",
		"--data-folder", "/tmp/my-app-data",
	})
	if err != nil {
		t.Fatalf("ParseCLIConfig() error = %v", err)
	}
	if cfg.DataFolder != "/tmp/my-app-data" {
		t.Fatalf("DataFolder = %q", cfg.DataFolder)
	}
}