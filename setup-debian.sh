#!/usr/bin/env bash
set -euo pipefail
cd -- "$(dirname -- "${BASH_SOURCE[0]}")"
sudo apt update
sudo apt install -y golang-go ffmpeg curl unzip ca-certificates xdg-utils
mkdir -p bin
case "$(uname -m)" in
  x86_64) YT=yt-dlp_linux; DENO=deno-x86_64-unknown-linux-gnu.zip ;;
  aarch64|arm64) YT=yt-dlp_linux_aarch64; DENO=deno-aarch64-unknown-linux-gnu.zip ;;
  *) echo "Unsupported CPU architecture"; exit 1 ;;
esac
TMP=$(mktemp -d)
trap 'rm -rf "$TMP"' EXIT
curl -fL "https://github.com/yt-dlp/yt-dlp/releases/latest/download/$YT" -o "$TMP/yt-dlp"
curl -fL "https://github.com/denoland/deno/releases/latest/download/$DENO" -o "$TMP/deno.zip"
unzip -q "$TMP/deno.zip" -d "$TMP"
install -m 0755 "$TMP/yt-dlp" bin/yt-dlp
install -m 0755 "$TMP/deno" bin/deno
bin/yt-dlp --version
bin/deno --version
GOTOOLCHAIN=local go test ./...
GOTOOLCHAIN=local go build -trimpath -o youtube-audio-toolkit .
rm -rf "$TMP"
trap - EXIT
echo "Build completed."
if [[ "${1:-}" != "--no-launch" ]]; then
  exec ./youtube-audio-toolkit
fi
