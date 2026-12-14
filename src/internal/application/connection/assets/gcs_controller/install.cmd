@echo off
rem Double-click to install. Starts install.ps1 without needing a PowerShell execution policy change.
powershell.exe -NoProfile -ExecutionPolicy Bypass -File "%~dp0install.ps1" %*
