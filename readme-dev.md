### dev guide

## compile from source

| Repo | Role |
|------|------|
| `appkit-desktop-web` | Spec + driver: flags, config, supervisor, renderer selection |
| `appkit-desktop-web-thin` | Thin renderer library (WebKitGTK / WKWebView / WebView2) |
| `appkit-desktop-web-fat` | Fat renderer library + alternate `main` that registers CEF |
| `appkit-webview-chromium` | `libchromium_webview.so` + CEF packaging scripts |
| `appkit-webview-firefox` | `libfirefox_webview.so` + FEF packaging scripts |

---

## Dependencies by OS

### All platforms

| Tool | Notes |
|------|-------|
| Go 1.22+ | `go test`, `go run`, `go build` |
| Git | sibling repos for local development |

### Thin renderer

The thin binary is pure Go (`CGO_ENABLED=0`) on Linux and Windows. macOS tray/window hooks require CGO at **build** time.

| OS | Build deps | Runtime deps (target machine) |
|----|------------|-------------------------------|
| **Linux** | Go only | `webkit2gtk-4.1`, `gtk3` |
| **macOS** | Go, Xcode/clang (CGO) | WKWebView (built in) |
| **Windows** | Go, MinGW optional for cross-compile | [WebView2 runtime](https://developer.microsoft.com/en-us/microsoft-edge/webview2/) |

**Linux package examples:**

```bash
# Arch
sudo pacman -S webkit2gtk-4.1 gtk3

# Debian / Ubuntu
sudo apt install libwebkit2gtk-4.1-dev libgtk-3-dev

# Fedora
sudo dnf install webkit2gtk4.1-devel gtk3-devel
```

**Windows build flag** (hides console window):

```bash
go build -ldflags="-H windowsgui" -o appkit-desktop-web.exe ./cmd/appkit-desktop-web
```

### Fat renderer

Fat needs CEF and the native wrapper built on the **same OS** you are targeting (no cross-compile for `libchromium_webview.so`).

| OS | Build deps | Runtime deps |
|----|------------|--------------|
| **Linux** | Go, `cmake`, C++20 compiler, CEF | Bundled in `dist-fat/` (or system CEF for dev) |
| **macOS** | Go, `cmake`, C++20 compiler, [CEF binary](https://cef-builds.spotifycdn.com/index.html) | Bundled, or `CEF_ROOT` for dev |
| **Windows** | Go, `cmake`, MSVC 2019+, [CEF binary](https://cef-builds.spotifycdn.com/index.html) | Bundled, or `CEF_ROOT` for dev |

**Linux CEF examples:**

```bash
# Arch (headers + wrapper sources included)
sudo pacman -S cef cmake go
# typical path: /usr/lib/cef

# Other distros: install a cef package or download a CEF binary distribution
export CEF_ROOT=/path/to/cef_binary_*
```

See [appkit-webview-chromium/readme-dev.md](https://github.com/codemodify/appkit-webview-chromium/blob/main/readme-dev.md) for CEF setup on macOS and Windows.

---

## Day-to-day development

### 1. Thin — fastest loop

Work in this repo. The thin renderer is always linked via `go.mod`.

```bash
cd appkit-desktop-web

# run tests
go test ./...

# build
CGO_ENABLED=0 go build -o appkit-desktop-web ./cmd/appkit-desktop-web

# run (thin is the default renderer)
./appkit-desktop-web --url https://example.com --in-process

# with tray + persistent profile
./appkit-desktop-web \
  --url https://example.com \
  --tray --data-folder /tmp/my-app-dev \
  --in-process
```

Use `--in-process` during development so the webview runs in the same process — easier to attach a debugger. Omit it to exercise the production supervisor/worker model.

**Iterate on the thin renderer** — edit `../appkit-desktop-web-thin`, then re-run from here. The `replace` directive in `go.mod` picks up local changes immediately.

### 2. Fat — CEF loop

Fat uses a different entrypoint in `appkit-desktop-web-fat` that registers the CEF renderer with the driver.

```bash
# one-time: build the native wrapper (if not already built)
cd ../appkit-webview-chromium
./scripts/build-native.sh

# dev run from the fat repo (system CEF, no packaging)
cd ../appkit-desktop-web-fat
CEF_DIR=/usr/lib/cef \
CHROMIUM_WEBVIEW_PATH=../appkit-webview-chromium/native/build \
LD_LIBRARY_PATH=/usr/lib/cef:../appkit-webview-chromium/native/build \
go run ./cmd/appkit-desktop-web \
  --url https://example.com \
  --renderer fat \
  --in-process
```

**Iterate on the fat renderer** — edit `../appkit-desktop-web-fat` or `../appkit-webview-chromium`, rebuild the native wrapper if C++ changed, then re-run.

### 3. Test both driver and renderers

```bash
# driver only
cd appkit-desktop-web && go test ./...

# fat renderer package
cd ../appkit-desktop-web-fat && go test ./...
```

`build-thin.sh` and `build-fat.sh` run these tests automatically unless you pass `--skip-tests`.

---

## Thin vs fat — how to swap

Thin and fat are not toggled by a single binary at link time. You pick an **entrypoint** at build time; the CLI can still select a renderer at runtime, but only backends registered into the binary are available.

### At a glance

| | Thin | Fat |
|---|------|-----|
| Entrypoint | `cmd/appkit-desktop-web/main.go` | `appkit-desktop-web-fat/cmd/appkit-desktop-web/main.go` |
| Build script | `./build-thin.sh` | `./build-fat.sh` |
| Output | `dist-thin/<os>-<arch>/appkit-desktop-web` (~10 MB) | `dist-fat/linux/appkit-desktop-web/` (~200 MB bundle) |
| Default `--renderer` | `thin` | `fat` |
| CEF / WebKit | OS webview at runtime | Bundled Chromium |

### Build-time wiring

**Thin entrypoint** — only the driver; thin renderer linked by default:

```go
// cmd/appkit-desktop-web/main.go
package main

import (
	"os"
	"github.com/codemodify/appkit-desktop-web/pkg"
)

func main() {
	os.Exit(pkg.RunCLI(os.Args))
}
```

**Fat entrypoint** — registers CEF, handles CEF subprocess args, then runs the driver:

```go
// appkit-desktop-web-fat/cmd/appkit-desktop-web/main.go
package main

import (
	"os"
	fat "github.com/codemodify/appkit-desktop-web-fat/pkg"
	driver "github.com/codemodify/appkit-desktop-web/pkg"
)

func main() {
	fat.Register() // calls pkg.RegisterFatRenderer

	if fat.NeedsExecuteProcess(os.Args) {
		if code := fat.ExecuteProcess(os.Args); code >= 0 {
			os.Exit(code)
		}
	}
	os.Exit(driver.RunCLI(os.Args))
}
```

`pkg.RegisterFatRenderer` (in `pkg/renderer_register.go`) wires the fat backend and sets the CLI default to `fat`. A thin-only build has no fat backend — passing `--renderer fat` returns an error.

### Runtime swap (within one binary)

| Binary built from | `--renderer thin` | `--renderer fat` |
|-------------------|-------------------|-------------------|
| Thin entrypoint | works (default) | error: fat not available |
| Fat entrypoint | works | works (default) |

Example — run thin backend from a fat build:

```bash
./dist-fat/linux/appkit-desktop-web/run-appkit-desktop-web.sh \
  --url https://example.com \
  --renderer thin
```

### Custom Go apps

| Goal | Approach |
|------|----------|
| Thin only | `import "github.com/codemodify/appkit-desktop-web/pkg"` → `pkg.RunCLI` or `pkg.Run(cfg, pkg.RendererThin)` |
| Fat only | Import fat, call `fat.Register()` before `pkg.RunCLI`, or `pkg.Run(cfg, pkg.RendererFat)` |
| Library, no CLI | `pkg.RunInProcess(cfg, renderer)` for debugging; `pkg.Run(cfg, renderer)` for production isolation |

```go
// minimal thin app
os.Exit(pkg.RunCLI(os.Args))

// programmatic
cfg := pkg.NewConfig("https://example.com")
err := pkg.Run(cfg, pkg.RendererThin)
```

---

## Release builds

| Scenario | Script | Main package | Output |
|----------|--------|--------------|--------|
| Thin | `./build-thin.sh` | `cmd/appkit-desktop-web` | `dist-thin/` |
| Fat | `./build-fat.sh` | `appkit-desktop-web-fat/cmd/appkit-desktop-web` | `dist-fat/` |

### Thin

```bash
./build-thin.sh              # all targets (linux, windows, darwin when possible)
./build-thin.sh --release    # stripped binaries
./build-thin.sh --skip-tests
```

```text
dist-thin/linux-amd64/appkit-desktop-web
dist-thin/windows-amd64/appkit-desktop-web.exe
dist-thin/darwin-amd64/appkit-desktop-web      # needs macOS host or osxcross
```

### Fat

```bash
./build-fat.sh                    # linux-amd64 bundle (.tar.xz)
./build-fat.sh --archive gz       # .tar.gz for broader compatibility
./build-fat.sh --release          # stripped binary
```

`build-fat.sh` will:

1. Run tests in `appkit-desktop-web-fat` and this driver
2. Build `libchromium_webview.so` + `cwv_helper` if missing
3. Cross-compile the fat entrypoint (`CGO_ENABLED=0`)
4. Package CEF runtime files into a self-contained directory

```text
dist-fat/linux/appkit-desktop-web/
  appkit-desktop-web          # driver binary
  cwv_helper                  # CEF subprocess
  libchromium_webview.so      # Go ↔ CEF wrapper
  libcef.so + lib*.so         # Chromium runtime
  locales/ + *.pak            # CEF resources
  run-appkit-desktop-web.sh   # launcher (sets CEF_DIR, LD_LIBRARY_PATH)
```

Distribute the entire folder (or the `.tar.xz` next to it).

```bash
./dist-fat/linux/appkit-desktop-web/run-appkit-desktop-web.sh \
  --url https://example.com --data-folder /tmp/my-app
```

---

## Architecture

```text
appkit-desktop-web (supervisor)
  └─ exec self --worker <renderer> <json-config>
       └─ renderer opens webview in child process
```

A native renderer crash (e.g. WebKit segfault) terminates the worker, not the driver. Use `--in-process` to disable this during development.

---

## Go API reference

| Function | Purpose |
|----------|---------|
| `pkg.RunCLI(args)` | Parse flags, select renderer, run; returns exit code |
| `pkg.ParseCLIConfig(args)` | Parse CLI flags without running |
| `pkg.Run(cfg, renderer)` | Run with full config and explicit renderer (supervised) |
| `pkg.RunInProcess(cfg, renderer)` | Run in current process (debug) |
| `pkg.Open(url)` | Open URL with defaults (`thin` renderer) |
| `pkg.RegisterFatRenderer(fn)` | Wire fat backend (called by fat entrypoint) |
| `pkg.DefaultRenderer()` | CLI default for `--renderer` |

Exit codes: `0` success, `1` runtime error, `2` usage error.

Worker/renderer crashes return `*pkg.ErrCrashed` with the signal name.



# renderers

- Thin — OS provides the browser
	- uses different engines depending on the OS

	| OS			| Engine		| Underlying technology		| Notes
	|----			|----			|----						|----
	| Linux			| WebKitGTK		| WebKit (Safari family)	| Requires `webkit2gtk` + `gtk3` on the system
	| macOS			| WKWebView		| WebKit (Safari engine)	| Tray + icons via Cocoa (CGO required to build)
	| Windows		| WebView2		| Chromium (Edge runtime)	| Requires WebView2 runtime; build with `-ldflags="-H windowsgui"`
	- stack:
	```text
	appkit-desktop-web-thin
	└─ abemedia/go-webview (purego)
		└─ libwebview.so (~108 KB, embedded)
				└─ WebKitGTK / WKWebView / WebView2 (system renderer)
	```
	- minimal binary size to download
	- risk of inconsistency from platform to platform
		- performance
		- rendering inconsistency
		- automation inconsistency

- Fat — bundles Chromium (CEF) or Firefox (FEF)
	- ships its own embedded browser, no dependency on need WebKit,GTK,Qt or WebView2
	- stack
	```text
	appkit-desktop-web-fat
	└─ appkit-webview-chromium (purego)
		└─ libchromium_webview.so
				└─ libcef.so + Resources/locales (bundled next to binary)
	```
	- binary size goes up compare to thing
	- same consistency of perf, rendering, automation
