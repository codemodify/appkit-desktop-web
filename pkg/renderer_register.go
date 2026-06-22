package pkg

import (
	"fmt"

	thin "github.com/codemodify/appkit-desktop-web-thin/pkg"
)

var (
	fatRunInProcess func(thin.Config) error
	defaultRenderer = RendererThin
)

// DefaultRenderer returns the CLI default for --renderer.
func DefaultRenderer() Renderer {
	return defaultRenderer
}

// RegisterFatRenderer wires the CEF-backed fat renderer into the driver.
// Called from the fat build entrypoint (appkit-desktop-web-fat/cmd/appkit-desktop-web).
func RegisterFatRenderer(fn func(thin.Config) error) {
	fatRunInProcess = fn
	defaultRenderer = RendererFat
}

func validateRenderer(renderer Renderer) error {
	if renderer == RendererFat && fatRunInProcess == nil {
		return fmt.Errorf("fat renderer is not available in this build (use ./build-fat.sh)")
	}
	return nil
}

// RunInProcess opens cfg with the given renderer in the current process.
// A native renderer crash will terminate this process.
func RunInProcess(cfg thin.Config, renderer Renderer) error {
	if err := cfg.Validate(); err != nil {
		return err
	}
	if err := validateRenderer(renderer); err != nil {
		return err
	}
	switch renderer {
	case RendererThin:
		return thin.RunInProcess(cfg)
	case RendererFat:
		return fatRunInProcess(cfg)
	default:
		return fmt.Errorf("unsupported renderer %q", renderer)
	}
}