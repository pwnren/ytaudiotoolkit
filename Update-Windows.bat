@echo off
cd /d "%~dp0"
if not exist "bin\yt-dlp.exe" (
  echo Run Setup-Windows.bat first.
  pause
  exit /b 1
)
bin\yt-dlp.exe -U
pause
