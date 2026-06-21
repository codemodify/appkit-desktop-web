package pkg

import (
	"testing"

	thin "github.com/codemodify/appkit-desktop-web-thin/pkg"
)

func TestNewConfigDefaults(t *testing.T) {
	cfg := NewConfig("https://example.com")
	if cfg.URL != "https://example.com" {
		t.Fatalf("URL = %q", cfg.URL)
	}
	if cfg.Width != thin.DefaultWidth {
		t.Fatalf("Width = %d, want %d", cfg.Width, thin.DefaultWidth)
	}
	if cfg.Title != "example.com" {
		t.Fatalf("Title = %q", cfg.Title)
	}
}