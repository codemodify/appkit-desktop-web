package pkg

import (
	thin "github.com/codemodify/appkit-desktop-web-thin/pkg"
)

// Run opens cfg with the given renderer in a supervised child process.
func Run(cfg thin.Config, renderer Renderer) error {
	if err := cfg.Validate(); err != nil {
		return err
	}
	if err := validateRenderer(renderer); err != nil {
		return err
	}
	return runSupervisor(cfg, renderer)
}