package pkg

import (
	"fmt"

	thin "github.com/codemodify/appkit-desktop-web-thin/pkg"
)

// RunInProcess opens cfg with the given renderer in the current process.
// A native renderer crash will terminate this process.
func RunInProcess(cfg thin.Config, renderer Renderer) error {
	if err := cfg.Validate(); err != nil {
		return err
	}
	switch renderer {
	case RendererThin:
		return thin.RunInProcess(cfg)
	case RendererFat:
		return fmt.Errorf("renderer %q is not implemented yet", renderer)
	default:
		return fmt.Errorf("unsupported renderer %q", renderer)
	}
}

// Run opens cfg with the given renderer in a supervised child process.
func Run(cfg thin.Config, renderer Renderer) error {
	if err := cfg.Validate(); err != nil {
		return err
	}
	if renderer == RendererFat {
		return fmt.Errorf("renderer %q is not implemented yet", renderer)
	}
	return runSupervisor(cfg, renderer)
}