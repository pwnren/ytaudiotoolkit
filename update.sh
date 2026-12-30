#!/usr/bin/env bash
set -euo pipefail
cd -- "$(dirname -- "${BASH_SOURCE[0]}")"
if [[ ! -x bin/yt-dlp ]]; then echo "Run setup-debian.sh first."; exit 1; fi
bin/yt-dlp -U
