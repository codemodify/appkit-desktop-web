package pkg

import thin "github.com/codemodify/appkit-desktop-web-thin/pkg"

// NewConfig returns a Config for url with defaults applied.
func NewConfig(url string) thin.Config {
	cfg := thin.Config{URL: url}
	_ = cfg.Validate()
	return cfg
}

// Open opens url in a desktop webview using the thin renderer and default settings.
// The webview runs in a child process for crash isolation.
func Open(url string) error {
	return Run(NewConfig(url), RendererThin)
}

// OpenInProcess opens url in the current process using the thin renderer.
// Prefer Open for production; use this for debugging.
func OpenInProcess(url string) error {
	return RunInProcess(NewConfig(url), RendererThin)
}