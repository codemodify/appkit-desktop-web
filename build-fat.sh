#!/usr/bin/env bash
set -euo pipefail

# Build appkit-desktop-web with the fat (CEF) renderer and package a
# self-contained Linux bundle.
#
# Usage:
#   ./build-fat.sh                    # build + package for linux-amd64 (.tar.xz)
#   ./build-fat.sh --archive gz       # package as .tar.gz instead
#   ./build-fat.sh --release          # stripped binary
#   ./build-fat.sh --skip-tests       # skip go test before building
#
# Requires:
#   - CEF installed (Arch: pacman -S cef) or CEF_ROOT set
#   - appkit-webview-chromium native wrapper built (see ../appkit-webview-chromium)

root_dir="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
fat_dir="$(cd "${root_dir}/../appkit-desktop-web-fat" && pwd)"
webview_dir="$(cd "${root_dir}/../appkit-webview-chromium" && pwd)"
cd "$root_dir"

app_name="appkit-desktop-web"
fat_main_pkg="./cmd/appkit-desktop-web"
out_dir="$root_dir/dist-fat"

release=0
skip_tests=0
archive_args=()

while [[ $# -gt 0 ]]; do
	case "$1" in
		--release) release=1; shift ;;
		--skip-tests) skip_tests=1; shift ;;
		--archive=*) archive_args+=("$1"); shift ;;
		--archive)
			if [[ $# -lt 2 ]]; then
				echo "missing value for --archive (use gz or xz)" >&2
				exit 2
			fi
			archive_args+=("$1" "$2")
			shift 2
			;;
		-h|--help)
			sed -n '2,15p' "$0"
			exit 0
			;;
		*)
			echo "unknown argument: $1" >&2
			exit 2
			;;
	esac
done

ldflags=()
if [[ "$release" -eq 1 ]]; then
	ldflags+=("-s" "-w")
fi

if [[ "$skip_tests" -eq 0 ]]; then
	echo "==> testing fat renderer packages"
	( cd "$fat_dir" && go test ./... )
	( cd "$root_dir" && go test ./... )
fi

if [[ ! -f "${webview_dir}/native/build/libchromium_webview.so" ]]; then
	echo "==> building appkit-webview-chromium native wrapper"
	( cd "$webview_dir" && ./scripts/build-native.sh )
fi

echo "==> building linux/amd64 fat driver (CGO_ENABLED=0)"
mkdir -p "$out_dir"
# Remove legacy staging binary from older build-fat.sh versions.
rm -f "${out_dir}/${app_name}"
staging_bin="$(mktemp "${out_dir}/.${app_name}.build.XXXXXX")"
cleanup() {
	rm -f "${staging_bin}"
}
trap cleanup EXIT
env CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
	go build -C "$fat_dir" -ldflags="${ldflags[*]}" -o "${staging_bin}" "$fat_main_pkg"

echo "==> packaging CEF bundle"
( cd "$webview_dir" && ./scripts/package-linux.sh "${archive_args[@]}" "$app_name" "${staging_bin}" "" "$out_dir/linux" )

bundle_dir="$out_dir/linux/${app_name}"
echo
echo "done. fat bundle:"
echo "  ${bundle_dir}/${app_name}"
echo "  ${bundle_dir}/run-${app_name}.sh"
echo
echo "run:"
echo "  ${bundle_dir}/run-${app_name}.sh --url https://example.com"