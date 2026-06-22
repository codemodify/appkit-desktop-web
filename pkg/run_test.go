package pkg

import (
	"testing"

	thin "github.com/codemodify/appkit-desktop-web-thin/pkg"
)

func TestValidateRendererRejectsFatWithoutRegistration(t *testing.T) {
	if err := validateRenderer(RendererFat); err == nil {
		t.Fatal("validateRenderer(RendererFat) = nil, want error without RegisterFatRenderer")
	}
}

func TestRunInProcessRejectsFatWithoutRegistration(t *testing.T) {
	cfg := thin.Config{URL: "https://example.com"}
	if err := RunInProcess(cfg, RendererFat); err == nil {
		t.Fatal("RunInProcess(fat) = nil, want error without RegisterFatRenderer")
	}
}

func TestRegisterFatRendererSetsDefaultRenderer(t *testing.T) {
	if DefaultRenderer() != RendererThin {
		t.Fatalf("DefaultRenderer() = %q, want thin before registration", DefaultRenderer())
	}
	RegisterFatRenderer(func(thin.Config) error { return nil })
	t.Cleanup(func() {
		RegisterFatRenderer(nil)
		defaultRenderer = RendererThin
	})
	if DefaultRenderer() != RendererFat {
		t.Fatalf("DefaultRenderer() = %q, want fat after registration", DefaultRenderer())
	}
}

func TestRegisterFatRendererEnablesFat(t *testing.T) {
	RegisterFatRenderer(func(cfg thin.Config) error {
		if cfg.URL != "https://example.com" {
			t.Fatalf("URL = %q", cfg.URL)
		}
		return nil
	})
	t.Cleanup(func() { RegisterFatRenderer(nil) })

	if err := validateRenderer(RendererFat); err != nil {
		t.Fatalf("validateRenderer(RendererFat) = %v, want nil after registration", err)
	}
	cfg := thin.Config{URL: "https://example.com"}
	if err := RunInProcess(cfg, RendererFat); err != nil {
		t.Fatalf("RunInProcess(fat) = %v, want nil with stub renderer", err)
	}
}