$ErrorActionPreference = "Stop"
Set-Location -LiteralPath $PSScriptRoot
function Refresh-Path {
    $env:PATH = [Environment]::GetEnvironmentVariable("Path","Machine") + ";" + [Environment]::GetEnvironmentVariable("Path","User") + ";" + $env:PATH
}
function Require-Program($program, $id) {
    if (-not (Get-Command $program -ErrorAction SilentlyContinue)) {
        if (-not (Get-Command winget -ErrorAction SilentlyContinue)) { throw "Install $program manually, then run setup again." }
        winget install --id $id --exact --accept-package-agreements --accept-source-agreements
        if ($LASTEXITCODE -ne 0) { throw "Installation of $program failed." }
        Refresh-Path
    }
    if (-not (Get-Command $program -ErrorAction SilentlyContinue)) { throw "Restart your terminal to refresh PATH, then rerun setup." }
}
Require-Program "go" "GoLang.Go"
Require-Program "ffmpeg" "Gyan.FFmpeg"
New-Item -ItemType Directory -Force bin | Out-Null
$arch = [System.Runtime.InteropServices.RuntimeInformation]::OSArchitecture.ToString()
if ($arch -eq "X64") { $yt = "yt-dlp.exe"; $deno = "deno-x86_64-pc-windows-msvc.zip" }
elseif ($arch -eq "Arm64") { $yt = "yt-dlp_arm64.exe"; $deno = "deno-aarch64-pc-windows-msvc.zip" }
else { throw "Unsupported Windows architecture." }
$tmp = Join-Path ([System.IO.Path]::GetTempPath()) ("audio-toolkit-" + [guid]::NewGuid().ToString())
New-Item -ItemType Directory $tmp | Out-Null
try {
    Invoke-WebRequest "https://github.com/yt-dlp/yt-dlp/releases/latest/download/$yt" -OutFile "$tmp\yt-dlp.exe"
    Invoke-WebRequest "https://github.com/denoland/deno/releases/latest/download/$deno" -OutFile "$tmp\deno.zip"
    Expand-Archive "$tmp\deno.zip" "$tmp\deno"
    Copy-Item "$tmp\yt-dlp.exe" "bin\yt-dlp.exe" -Force
    Copy-Item "$tmp\deno\deno.exe" "bin\deno.exe" -Force
} finally { Remove-Item -LiteralPath $tmp -Recurse -Force }
$env:GOTOOLCHAIN = "local"
go test ./...
if ($LASTEXITCODE -ne 0) { throw "Tests failed." }
go build -trimpath -o YouTube-Audio-Toolkit.exe .
if ($LASTEXITCODE -ne 0) { throw "Build failed." }
Start-Process -FilePath ".\YouTube-Audio-Toolkit.exe"
