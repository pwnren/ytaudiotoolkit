# YouTube Audio Toolkit — Go edition

A cross-platform conversion of the original Python/Tkinter YouTube Audio Toolkit v1.0. A Go program serves a private, loopback-only interface in your default browser; there is no remote web application, cloud account or hosted service. The Go app delegates permitted audio retrieval and conversion to yt-dlp and FFmpeg. No Python interpreter is required when using the bundled-install standalone yt-dlp executable.

## Debian 13 (amd64 or arm64)

Extract this archive. Open a terminal in the extracted folder and run:

```bash
bash setup-debian.sh
```

This installs Go/FFmpeg, downloads yt-dlp and Deno from their official GitHub releases into the project-local bin/ folder, runs the unit tests, builds the program, and opens your browser. It uses sudo for Debian packages only. To build without launching, pass --no-launch.

Later:
```bash
bash launch.sh
```

To update the local yt-dlp executable: `bash update.sh`.

## Windows 10/11

Double-click Setup-Windows.bat. It uses WinGet for Go and FFmpeg if they are missing, downloads the standalone tools, runs the Go tests/build and launches the application. If WinGet installs Go or FFmpeg but PATH is not updated, reopen the terminal and run setup again.

Later, double-click Launch-Windows.bat. Update-Windows.bat updates yt-dlp.

## Workflow

1. Paste HTTPS YouTube links or import a plain-text list.
2. Set the destination (the default is Music/YouTube Audio) and audio format: MP3 or M4A.
3. Choose the quality target. Higher bitrates cannot restore missing source quality.
4. Optionally process playlists and track previously downloaded URLs per format.
5. Confirm you have permission to download the content, then start. The log and progress display update locally.
6. Stop cancels the current batch and its downloader process tree. Partial output may remain. Use Quit (or Ctrl+C in the terminal) to stop the local app.

A full folder path replaces the original native Browse dialog; browser security prevents reliably selecting arbitrary local destination paths. Open launches the chosen folder in the system file manager. Progress counts links, not individual playlist videos. Review logs for item-level failures. The app will not overwrite existing output files.

## Dependencies and development

Go 1.22+, FFmpeg and FFprobe, yt-dlp, Deno (recommended). No third-party Go libraries. For development, install the dependencies in PATH or place standalone yt-dlp and Deno in bin/ next to your compiled executable:

```bash
go test ./...
go build -o youtube-audio-toolkit .
./youtube-audio-toolkit
```

The launcher binds an ephemeral port on 127.0.0.1 and verifies a random session token and Host header on API calls. It does not request account credentials or browser cookies.

Official sources: https://github.com/yt-dlp/yt-dlp, https://github.com/denoland/deno, https://ffmpeg.org/

Use only for content you own or are authorized to download and where platform terms allow. Downloads require internet access. The app is local after installation.
