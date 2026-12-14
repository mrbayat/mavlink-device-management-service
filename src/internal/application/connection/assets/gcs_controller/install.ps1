#Requires -Version 5.1
# Connection package launcher for a Windows ground station (GCS side).
#
# The installer itself ships inside the software zip next to this file, so it
# always matches the version it installs. This script only unpacks that zip
# and hands over. All arguments are passed through, for example:
#   install.cmd                          (menu; asks for Administrator)
#   install.cmd -Install all -Yes
#   install.cmd -Status
# This file must stay pure ASCII (Windows PowerShell 5.1 reads it as ANSI).
$ErrorActionPreference = 'Stop'
$prefix = '[mavlink-device-gcs-connector-package]'
$zipGlob = 'mavlink-device-gcs-connector-*.zip'

function Stop-WithError {
    param([Parameter(Mandatory = $true)][string]$Message)
    Write-Host "$prefix ERROR: $Message" -ForegroundColor Red
    exit 1
}

$identity = [Security.Principal.WindowsIdentity]::GetCurrent()
$principal = New-Object Security.Principal.WindowsPrincipal($identity)
if (-not $principal.IsInRole([Security.Principal.WindowsBuiltInRole]::Administrator)) {
    # Start again elevated in a window that stays open, so the result can be read.
    $relaunch = @('-NoProfile', '-ExecutionPolicy', 'Bypass', '-NoExit', '-File', ('"' + $PSCommandPath + '"')) + $args
    try {
        Start-Process -FilePath 'powershell.exe' -Verb RunAs -ArgumentList $relaunch
    } catch {
        Stop-WithError 'Administrator rights are required and were not granted.'
    }
    exit 0
}

$zips = @(Get-ChildItem -LiteralPath $PSScriptRoot -Filter $zipGlob -File -ErrorAction SilentlyContinue)
if ($zips.Count -eq 0) {
    Stop-WithError "no $zipGlob next to this script. The package was created before any connector software was uploaded to Management; upload it and create the package again."
}
if ($zips.Count -gt 1) {
    Stop-WithError ("expected exactly one {0} in {1}; found {2}" -f $zipGlob, $PSScriptRoot, $zips.Count)
}

$work = Join-Path ([IO.Path]::GetTempPath()) ('mavlink-gcs-package-' + [guid]::NewGuid().ToString('N'))
$code = 1
try {
    try {
        Expand-Archive -LiteralPath $zips[0].FullName -DestinationPath $work -Force
    } catch {
        Stop-WithError ("failed to extract {0}: {1}" -f $zips[0].Name, $_.Exception.Message)
    }
    $installer = Join-Path (Join-Path $work 'installer') 'install.ps1'
    if (-not (Test-Path -LiteralPath $installer -PathType Leaf)) {
        Stop-WithError ("{0} has no installer\install.ps1. It is a connector package older than 0.2.0; upload a current connector package to Management and create the package again." -f $zips[0].Name)
    }
    # A separate process keeps the installer's own exit code and parameters intact.
    & powershell.exe -NoProfile -ExecutionPolicy Bypass -File $installer -PackageDir $PSScriptRoot @args
    $code = $LASTEXITCODE
} finally {
    if ((Split-Path -Leaf $work) -like 'mavlink-gcs-package-*' -and (Test-Path -LiteralPath $work)) {
        Remove-Item -LiteralPath $work -Recurse -Force -ErrorAction SilentlyContinue
    }
}
exit $code
