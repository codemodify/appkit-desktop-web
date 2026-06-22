// Package pkg is the driver for appkit desktop web apps.
//
// It parses CLI flags, selects a renderer (thin or fat), and delegates
// rendering to github.com/codemodify/appkit-desktop-web-thin. The fat
// renderer is registered at startup by appkit-desktop-web-fat/cmd/appkit-desktop-web.
//
// Quick start:
//
//	os.Exit(pkg.RunCLI(os.Args))
package pkg