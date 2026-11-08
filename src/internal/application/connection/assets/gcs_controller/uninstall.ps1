#Requires -Version 5.1
# Uninstall mavlink-device-gcs-connector and purge local config/certs.
$ErrorActionPreference = 'Stop'

$ServiceName = 'mavlink-device-gcs-connector'
$BinDir = 'C:\Program Files\mavlink-device-gcs-connector'
$DataDir = 'C:\ProgramData\mavlink-device-gcs-connector'
$LogPrefix = '[mavlink-device-gcs-connector-uninstall]'

function Test-IsAdministrator {
    $id = [Security.Principal.WindowsIdentity]::GetCurrent()
    $principal = New-Object Security.Principal.WindowsPrincipal($id)
    return $principal.IsInRole([Security.Principal.WindowsBuiltInRole]::Administrator)
}

function Write-Log {
    param(
        [Parameter(Mandatory = $true)][ValidateSet('INFO', 'SUCCESS', 'WARNING', 'ERROR', 'DEBUG')][string]$Level,
        [Parameter(Mandatory = $true)][string]$Message
    )
    $color = switch ($Level) {
        'SUCCESS' { 'Green' }
        'WARNING' { 'Yellow' }
        'ERROR' { 'Red' }
        'DEBUG' { 'DarkGray' }
        default { 'Cyan' }
    }
    Write-Host ("{0} [{1}] {2}" -f $LogPrefix, $Level, $Message) -ForegroundColor $color
}

function Die {
    param([Parameter(Mandatory = $true)][string]$Message)
    Write-Log -Level ERROR -Message $Message
    throw $Message
}

function Require-Administrator {
    if (-not (Test-IsAdministrator)) {
        Die "Administrator required; re-run PowerShell as Administrator: .\uninstall.ps1"
    }
}

function Confirm-Uninstall {
    Write-Host ''
    Write-Host 'WARNING: Uninstall will:'
    Write-Host "  - stop and delete Windows service $ServiceName"
    Write-Host "  - remove $BinDir"
    Write-Host "  - remove $DataDir (connector.yaml and all certs)"
    Write-Host 'This cannot be undone.'
    $answer = Read-Host 'Type YES to confirm Uninstall'
    if ($answer -ne 'YES') {
        Write-Log -Level WARNING -Message 'Uninstall cancelled'
        return $false
    }
    return $true
}

function Remove-ConnectorService {
    $existing = Get-Service -Name $ServiceName -ErrorAction SilentlyContinue
    if ($null -eq $existing) {
        Write-Log -Level WARNING -Message "service $ServiceName not found"
        return
    }
    if ($existing.Status -ne 'Stopped') {
        Write-Log -Level INFO -Message "stopping $ServiceName"
        Stop-Service -Name $ServiceName -Force
    }
    Write-Log -Level INFO -Message "deleting service $ServiceName"
    & sc.exe delete $ServiceName | Out-Null
    if ($LASTEXITCODE -ne 0) {
        Die "sc.exe delete failed with exit $LASTEXITCODE"
    }
}

function Remove-PathIfExists {
    param(
        [Parameter(Mandatory = $true)][string]$Path,
        [Parameter(Mandatory = $true)][string]$Label
    )
    if (-not (Test-Path -LiteralPath $Path)) {
        Write-Log -Level WARNING -Message "$Label already absent: $Path"
        return
    }
    Write-Log -Level INFO -Message "removing $Path"
    Remove-Item -Recurse -Force -LiteralPath $Path
}

Require-Administrator
if (-not (Confirm-Uninstall)) {
    exit 0
}

Write-Log -Level INFO -Message 'starting Uninstall'
Remove-ConnectorService
Remove-PathIfExists -Path $BinDir -Label 'bin directory'
Remove-PathIfExists -Path $DataDir -Label 'data directory (yaml + certs)'
Write-Log -Level SUCCESS -Message 'Uninstall complete'
