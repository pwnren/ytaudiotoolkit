@echo off
cd /d "%~dp0"
if not exist "YouTube-Audio-Toolkit.exe" (
  echo Run Setup-Windows.bat first.
  pause
  exit /b 1
)
start "" "%~dp0YouTube-Audio-Toolkit.exe"
