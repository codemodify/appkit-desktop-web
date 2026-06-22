#!/usr/bin/env bash
set -euo pipefail

# Cross-platform build for appkit-desktop-web (driver + thin renderer only).
# Builds cmd/appkit-desktop-web — does not link appkit-desktop-web-fat or CEF.
#
# Usage:
#   ./build-thin.sh              # build all targets for this host + cross targets
#   ./build-thin.sh --release    # stripped binaries
#   ./build-thin.sh --skip-tests # skip go test before building
#
# macOS binaries require CGO and must be built on macOS (or with osxcross).
# Linux and Windows can be cross-compiled from any host.

root_dir="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
cd "$root_dir"

app_name="appkit-desktop-web"
main_pkg="./cmd/appkit-desktop-web"
out_dir="$root_dir/dist-thin"

release=0
skip_tests=0

for arg in "$@"; do
	case "$arg" in
		--release) release=1 ;;
		--skip-tests) skip_tests=1 ;;
		-h|--help)
			sed -n '2,12p' "$0"
			exit 0
			;;
		*)
			echo "unknown argument: $arg" >&2
			exit 2
			;;
	esac
done

ldflags=()
if [[ "$release" -eq 1 ]]; then
	ldflags+=("-s" "-w")
fi

host_os="$(go env GOOS)"
host_arch="$(go env GOARCH)"

if command -v xcrun >/dev/null 2>&1 && xcrun --find clang >/dev/null 2>&1; then
	has_darwin_sdk=1
else
	has_darwin_sdk=0
fi

has_osxcross=0
if command -v x86_64-apple-darwin-clang >/dev/null 2>&1; then
	has_osxcross=1
fi

if [[ "$skip_tests" -eq 0 ]]; then
	echo "==> testing (host: ${host_os}/${host_arch})"
	go test ./...
fi

rm -rf "$out_dir"
mkdir -p "$out_dir"

build_one() {
	local goos="$1"
	local goarch="$2"
	local cgo="${3:-0}"

	local name="$app_name"
	local ext=""
	if [[ "$goos" == "windows" ]]; then
		name="${app_name}.exe"
		ext=".exe"
	fi

	local dir="$out_dir/${goos}-${goarch}"
	mkdir -p "$dir"

	local target_ldflags=("${ldflags[@]}")
	if [[ "$goos" == "windows" ]]; then
		target_ldflags=("-H" "windowsgui" "${target_ldflags[@]}")
	fi

	echo "==> building ${goos}/${goarch} (CGO_ENABLED=${cgo})"
	env CGO_ENABLED="$cgo" GOOS="$goos" GOARCH="$goarch" \
		go build -ldflags="${target_ldflags[*]}" -o "$dir/$name" "$main_pkg"

	if command -v shasum >/dev/null 2>&1; then
		( cd "$dir" && shasum -a 256 "$name" ) >> "$out_dir/SHA256SUMS"
	elif command -v sha256sum >/dev/null 2>&1; then
		( cd "$dir" && sha256sum "$name" ) >> "$out_dir/SHA256SUMS"
	fi

	echo "    -> dist-thin/${goos}-${goarch}/${name}"
}

echo "==> output: $out_dir"

# Linux: pure Go (WebKitGTK loaded at runtime on the target machine).
build_one linux amd64 0
build_one linux arm64 0

# Windows: pure Go (WebView2 runtime required on the target machine).
build_one windows amd64 0
build_one windows arm64 0

# macOS: Cocoa tray/window hooks require CGO.
build_darwin() {
	local goarch="$1"
	if [[ "$host_os" == "darwin" && "$host_arch" == "$goarch" ]]; then
		build_one darwin "$goarch" 1
		return
	fi
	if [[ "$has_osxcross" -eq 1 ]]; then
		local cc="x86_64-apple-darwin-clang"
		if [[ "$goarch" == "arm64" ]]; then
			cc="aarch64-apple-darwin-clang"
		fi
		echo "==> building darwin/${goarch} (CGO via osxcross)"
		local name="$app_name"
		local dir="$out_dir/darwin-${goarch}"
		mkdir -p "$dir"
		env CGO_ENABLED=1 GOOS=darwin GOARCH="$goarch" CC="$cc" \
			go build -ldflags="${ldflags[*]}" -o "$dir/$name" "$main_pkg"
		echo "    -> dist-thin/darwin-${goarch}/${name}"
		return
	fi
	echo "==> skipping darwin/${goarch} (needs macOS host or osxcross; CGO required)"
}

if [[ "$host_os" == "darwin" ]]; then
	build_one darwin amd64 1
	build_one darwin arm64 1
else
	build_darwin amd64
	build_darwin arm64
fi

echo
echo "done. artifacts:"
find "$out_dir" -maxdepth 2 -type f ! -name SHA256SUMS | sort
if [[ -f "$out_dir/SHA256SUMS" ]]; then
	echo
	echo "checksums: dist-thin/SHA256SUMS"
fi