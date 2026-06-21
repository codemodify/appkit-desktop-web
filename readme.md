# usage
- `appkit-desktop-web --tray --data-folder ~/.local/share/my-app https://example.com`

# appkit-desktop-web
- Driver and spec for desktop apps whose UI is a web page (local or remote URL).
- it is the **initiator**
	- parses configuration
	- manages app lifecycle (window, tray, crash isolation)
	- delegates rendering to a pluggable backend
	- it does not paint pixels itself
- The driver owns the user-facing CLI and shared `Config`.
- Each renderer implements the same contract: given a validated `Config`
	- open a window and navigate to the URL.

## Projects

| Project | Role | Binary size | Similar to |
|---|---|---|---|
| [appkit-desktop-web](https://github.com/codemodify/appkit-desktop-web) | Spec + driver | — | — |
| [appkit-desktop-web-thin](https://github.com/codemodify/appkit-desktop-web-thin) | Renderer (OS webview) | ~10 MB | Tauri, Wails, Pake, Energy |
| [appkit-desktop-web-fat](https://github.com/codemodify/appkit-desktop-web-fat) | Renderer (bundled Chromium) | ~200 MB | Electron |

`thin` uses the **OS-native webview**. Does not bundle Chrome or Firefox.

| OS | Engine | Underlying technology | Notes |
|---|---|---|---|
| **Linux** | WebKitGTK | WebKit (Safari family) | Requires `webkit2gtk` + `gtk3` on the system |
| **macOS** | WKWebView | WebKit (Safari engine) | Tray + icons via Cocoa (CGO required to build) |
| **Windows** | WebView2 | Chromium (Edge runtime) | Requires WebView2 runtime; build with `-ldflags="-H windowsgui"` |

renderer stack:
```
abemedia/go-webview (purego)
  └─ libwebview.so (~108 KB, embedded)
       └─ WebKitGTK / WKWebView / WebView2 (system renderer)
```

`fat` uses **bundled Chromium**. Full Chrome compatibility, larger binary (~200 MB).

## Requirements

- Go 1.26+
- **Linux:** `webkit2gtk-4.1`, `gtk3`, desktop system tray for `--tray`
- **macOS:** Xcode/clang (CGO) to build; WKWebView is built into macOS
- **Windows:** WebView2 runtime; build GUI binary with `-ldflags="-H windowsgui"`
- **Fat renderer:** TBD (bundled Chromium runtime)


### Subprocess isolation
```
appkit-desktop-web (supervisor)
  └─ exec renderer --worker <json-config>
       └─ renderer opens webview in child process
```

A native renderer crash (e.g. WebKit segfault) terminates the worker, not the driver.

### Flags
| Flag | Default | Description |
|---|---|---|
| `--renderer` | `thin` | Renderer backend: `thin` or `fat` |
| `--title` | URL host | Window title |
| `--width` | `1200` | Window width (px) |
| `--height` | `780` | Window height (px) |
| `--debug` | `false` | Enable devtools when supported |
| `--in-process` | `false` | Disable subprocess crash isolation |
| `--tray` | `false` | Show system tray icon |
| `--minimize-to-tray` | `false` | Minimize hides to tray (requires `--tray`) |
| `--close-to-tray` | `true` | Close hides to tray instead of quitting (requires `--tray`) |
| `--tray-icon` | `favicon.ico` | Custom tray/window icon path |
| `--data-folder` | — | Persistent profile + housekeeping directory |

## Build All
- `./build.sh --release`

## Build Manual
- Linux
	- `sudo pacman -S webkit2gtk-4.1 gtk3`
	- cd appkit-desktop-web
	- CGO_ENABLED=0 go build -o appkit-desktop-web ./cmd/appkit-desktop-web
- macOS
	- `go build -o appkit-desktop-web ./cmd/appkit-desktop-web`
- Windows
	- `go build -ldflags="-H windowsgui" -o appkit-desktop-web.exe ./cmd/appkit-desktop-web`

## Use in Go custom apps
```go
package main

import (
    "os"

    "github.com/codemodify/appkit-desktop-web/pkg"
)

func main() {
    os.Exit(pkg.RunCLI(os.Args))
}
```

| Function | Purpose |
|---|---|
| `pkg.RunCLI(args)` | Parse flags, select renderer, run; returns exit code |
| `pkg.ParseCLIConfig(args)` | Parse CLI flags without running |
| `pkg.Run(cfg, renderer)` | Run with full config and explicit renderer |
| `pkg.RunInProcess(cfg, renderer)` | Run in current process (debug) |
| `pkg.Open(url)` | Open URL with defaults (`thin` renderer) |

Exit codes: `0` success, `1` runtime error, `2` usage error.

Worker/renderer crashes return `*pkg.ErrCrashed` with the signal name.



