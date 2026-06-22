package pkg

import (
	"flag"
	"fmt"
	"io"
	"os"

	thin "github.com/codemodify/appkit-desktop-web-thin/pkg"
)

const CLIName = "appkit-desktop-web"

// RunCLI parses command-line arguments and opens the requested URL.
// It is intended to be called from main with os.Args.
//
// Exit codes: 0 success, 1 runtime error, 2 usage error.
func RunCLI(args []string) int {
	if len(args) >= 2 && args[1] == WorkerFlag {
		return runWorkerCLI(args[2:], os.Stderr)
	}
	return runSupervisorCLI(args, os.Stderr)
}

// ParseCLIConfig parses flags and returns a Config, renderer, and whether
// to run in-process. Intended for tools that want CLI parsing without executing.
func ParseCLIConfig(args []string) (thin.Config, Renderer, bool, error) {
	fs := flag.NewFlagSet(args[0], flag.ContinueOnError)
	fs.SetOutput(io.Discard)

	var (
		urlFlag        = fs.String("url", "", "URL to open (http(s):// or file://)")
		renderer       = fs.String("renderer", string(DefaultRenderer()), "renderer backend: thin or fat")
		title          = fs.String("title", "", "window title (default: URL host)")
		width          = fs.Int("width", thin.DefaultWidth, "window width in pixels")
		height         = fs.Int("height", thin.DefaultHeight, "window height in pixels")
		debug          = fs.Bool("debug", false, "enable devtools when supported")
		inProcess      = fs.Bool("in-process", false, "run webview in this process (no crash isolation)")
		tray           = fs.Bool("tray", false, "show a system tray icon")
		minimizeToTray = fs.Bool("minimize-to-tray", false, "hide to tray when minimized (requires --tray)")
		closeToTray    = fs.Bool("close-to-tray", true, "hide to tray on close instead of quitting (requires --tray)")
		trayIcon       = fs.String("tray-icon", "", "path to tray/window icon (default: site favicon.ico)")
		dataFolder     = fs.String("data-folder", "", "folder for profile and housekeeping data across restarts")
		useGPU         = fs.Bool("use-gpu", true, "use hardware-accelerated rendering (WebKit on thin, CEF on fat)")
	)

	if err := fs.Parse(args[1:]); err != nil {
		return thin.Config{}, "", false, err
	}

	if len(fs.Args()) > 0 {
		return thin.Config{}, "", false, fmt.Errorf("unexpected arguments: %v (use --url)", fs.Args())
	}

	r, err := ParseRenderer(*renderer)
	if err != nil {
		return thin.Config{}, "", false, err
	}

	cfg := thin.Config{
		URL:        *urlFlag,
		Title:      *title,
		Width:      *width,
		Height:     *height,
		Debug:      *debug,
		Tray:       *tray,
		TrayIcon:   *trayIcon,
		DataFolder: *dataFolder,
		GPUMode:    thin.BoolPtr(*useGPU),
	}
	if *tray {
		cfg.MinimizeToTray = thin.BoolPtr(*minimizeToTray)
		cfg.CloseToTray = thin.BoolPtr(*closeToTray)
	}

	if err := cfg.Validate(); err != nil {
		return thin.Config{}, "", false, err
	}

	return cfg, r, *inProcess, nil
}

func runSupervisorCLI(args []string, stderr io.Writer) int {
	cfg, renderer, inProcess, err := ParseCLIConfig(args)
	if err != nil {
		printCLIUsage(args[0], stderr)
		fmt.Fprintf(stderr, "%s: %v\n", CLIName, err)
		return 2
	}

	if inProcess {
		err = RunInProcess(cfg, renderer)
	} else {
		err = Run(cfg, renderer)
	}
	if err != nil {
		fmt.Fprintf(stderr, "%s: %v\n", CLIName, err)
		return 1
	}
	return 0
}

func runWorkerCLI(args []string, stderr io.Writer) int {
	if len(args) != 2 {
		fmt.Fprintf(stderr, "%s: %s expects <renderer> <json-config>\n", CLIName, WorkerFlag)
		return 2
	}

	renderer, err := ParseRenderer(args[0])
	if err != nil {
		fmt.Fprintf(stderr, "%s: %v\n", CLIName, err)
		return 2
	}

	cfg, err := ParseWorkerConfig(args[1])
	if err != nil {
		fmt.Fprintf(stderr, "%s: %v\n", CLIName, err)
		return 2
	}

	if err := RunInProcess(cfg, renderer); err != nil {
		fmt.Fprintf(stderr, "%s: %v\n", CLIName, err)
		return 1
	}
	return 0
}

func printCLIUsage(prog string, w io.Writer) {
	fmt.Fprintf(w, "Usage: %s [flags]\n\n", prog)
	fmt.Fprintln(w, "Open a URL in a desktop webview window.")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Flags:")
	fmt.Fprintln(w, "  -url string")
	fmt.Fprintln(w, "        URL to open (http(s):// or file://) (required)")
	fmt.Fprintln(w, "  -renderer string")
	fmt.Fprintln(w, "        renderer backend: thin or fat (default thin)")
	fmt.Fprintln(w, "  -title string")
	fmt.Fprintln(w, "        window title (default: URL host)")
	fmt.Fprintf(w, "  -width int\n        window width in pixels (default %d)\n", thin.DefaultWidth)
	fmt.Fprintf(w, "  -height int\n        window height in pixels (default %d)\n", thin.DefaultHeight)
	fmt.Fprintln(w, "  -debug")
	fmt.Fprintln(w, "        enable devtools when supported")
	fmt.Fprintln(w, "  -in-process")
	fmt.Fprintln(w, "        run webview in this process (no crash isolation)")
	fmt.Fprintln(w, "  -tray")
	fmt.Fprintln(w, "        show a system tray icon")
	fmt.Fprintln(w, "  -minimize-to-tray")
	fmt.Fprintln(w, "        hide to tray when minimized (requires -tray)")
	fmt.Fprintln(w, "  -close-to-tray")
	fmt.Fprintln(w, "        hide to tray on close instead of quitting (requires -tray, default true)")
	fmt.Fprintln(w, "  -tray-icon string")
	fmt.Fprintln(w, "        path to tray/window icon (default: site favicon.ico)")
	fmt.Fprintln(w, "  -data-folder string")
	fmt.Fprintln(w, "        folder for browser profile and housekeeping data across restarts")
	fmt.Fprintln(w, "  -use-gpu")
	fmt.Fprintln(w, "        use hardware-accelerated rendering (default true)")
}