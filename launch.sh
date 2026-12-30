#!/usr/bin/env bash
set -euo pipefail
cd -- "$(dirname -- "${BASH_SOURCE[0]}")"
if [[ ! -x youtube-audio-toolkit ]]; then
  echo "Run bash setup-debian.sh first."
  exit 1
fi
exec ./youtube-audio-toolkit
