package pkg

import (
	"fmt"
	"strings"
)

// Renderer identifies which backend paints the web page.
type Renderer string

const (
	RendererThin Renderer = "thin"
	RendererFat  Renderer = "fat"
)

// ParseRenderer normalizes and validates a renderer name.
func ParseRenderer(name string) (Renderer, error) {
	r := Renderer(strings.ToLower(strings.TrimSpace(name)))
	switch r {
	case RendererThin, RendererFat:
		return r, nil
	default:
		return "", fmt.Errorf("unsupported renderer %q (want thin or fat)", name)
	}
}