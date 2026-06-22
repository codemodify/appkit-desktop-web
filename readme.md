#### appkit-desktop-web
- This project is the SPEC + Driver + packaging tools for a Desktop Web App.
- It sets the rules for: CLI, config, lifecycle, tray icon, crash-isolated supervision.
- It does not create windows, render pages or paint pixels
- Rendering is delegated to a pluggable backend.
- Pluggable backend is a WebView that renders a page, either from URL or embedded.
- WebView embeds a browser engine, either provided by OS (thin) or one carried around (fat).
- This project offers mechanisms to achieve two approaches
	- small package (thin) with risks of inconsistencies
	- large package (fat) with consistent behavior

> &nbsp;
> What does it mean in English
>	- run `appkit-desktop-web` to open any URL as app
>	- run `appkit-desktop-web` to embed static HTML/CSS/JS
>	- use `appkit-desktop-web` to embed an app (electron/tauri style)
>	- all 3 use cases offer optional systray icon + menus for it
>	- apps are Go lang based
> &nbsp;


#### backend
```text
├── appkit-desktop-web/          ← this repo
├── appkit-desktop-web-thin/     ← OS provided WebView renderer (~10 MB bundle)
├── appkit-desktop-web-fat/      ← embeds Chromium or Firefox renderer
├── appkit-webview-chromium/     ← Chromium WebView renderer via CEF native wrapper (~200 MB bundle)
└── appkit-webview-firefox/      ← Firefox WebView renderer via FEF native wrapper (~200 MB bundle)
```

#### usage
```bash
appkit-desktop-web
  --url https://example.com            # URL to open
  --tray                               # show tray icon, closes to tray, default false
  --tray-icon                          # custom tray icon path, default favicon.ico from page
  --close-to-tray                      # requires tray, on close hides to tray, it won't quit, default true
  --minimize-to-tray                   # requires tray, on minimize hides to tray, default false
  --data-folder ~/.local/share/my-app  # browser house-keeping / profile storage
  --renderer thin                      # `thin` or `fat`
  --title test-window-title            # override window title, default from URL/embedded
  --width 1000                         # default 1200
  --height 1000                        # default 780
  --debug                              # enable devtools when supported, default false
  --in-process                         # disable subprocess crash isolation, default false
  --use-gpu                            # hardware-accelerated rendering, default true
```

#### use from prebuilt downloads
- Thin (~10 MB single binary; the OS must provide the webview)
	- Linux (runtime deps: `webkit2gtk-4.1`, `gtk3`)
		```sh
		sudo pacman -S webkit2gtk-4.1 gtk3
		curl -fL -o appkit-desktop-web https://github.com/codemodify/appkit-desktop-web/releases/latest/download/appkit-desktop-web-linux-amd64
		chmod +x appkit-desktop-web
		./appkit-desktop-web --url https://example.com
		```

	- Mac (runtime deps: WKWebView is built into the OS, nothing needed)
		```sh
		- curl -fL -o appkit-desktop-web https://github.com/codemodify/appkit-desktop-web/releases/latest/download/appkit-desktop-web-darwin-arm64
		- chmod +x appkit-desktop-web
		- ./appkit-desktop-web --url https://example.com
		```

	- Windows (runtime deps: install WebView2 runtime)
		```powershell
		# download + install https://developer.microsoft.com/en-us/microsoft-edge/webview2
		curl.exe -fL -o appkit-desktop-web.exe https://github.com/codemodify/appkit-desktop-web/releases/latest/download/appkit-desktop-web-windows-amd64.exe
		.\appkit-desktop-web.exe --url https://example.com
		```

- Fat (~200 MB self-contained bundle; ships Chromium/Firefox, no OS WebView needed)
	- Linux
		```sh
		curl -fL -o appkit-desktop-web.tar.xz https://github.com/codemodify/appkit-desktop-web/releases/latest/download/appkit-desktop-web-linux-x86_64.tar.xz
		tar -xJf appkit-desktop-web.tar.xz
		./appkit-desktop-web/run-appkit-desktop-web.sh --url https://example.com
		```

	- Mac
		```sh
		curl -fL -o appkit-desktop-web.tar.xz https://github.com/codemodify/appkit-desktop-web/releases/latest/download/appkit-desktop-web-darwin-arm64.tar.xz
		tar -xJf appkit-desktop-web.tar.xz
		./appkit-desktop-web/run-appkit-desktop-web.sh --url https://example.com
		```

	- Windows
		```powershell
		curl.exe -fL -o appkit-desktop-web.zip https://github.com/codemodify/appkit-desktop-web/releases/latest/download/appkit-desktop-web-windows-x86_64.zip
		tar.exe -xf appkit-desktop-web.zip
		.\appkit-desktop-web\appkit-desktop-web.exe --url https://example.com
		```

#### use by compiling
see [readme-dev # compile from source](./readme-dev.md#compile-from-source)

#### technical + dev stuff
see [readme-dev](./readme-dev.md)
