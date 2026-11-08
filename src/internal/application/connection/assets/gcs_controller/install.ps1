#Requires -Version 5.1
# Install / manage mavlink-device-gcs-connector from a gcs_controller connection package folder.
$ErrorActionPreference = 'Stop'

$ScriptDir = $PSScriptRoot
$ServiceName = 'mavlink-device-gcs-connector'
$BinDir = 'C:\Program Files\mavlink-device-gcs-connector'
$DataDir = 'C:\ProgramData\mavlink-device-gcs-connector'
$LiveConfig = Join-Path $DataDir 'connector.yaml'
$ExeName = 'mavlink-device-gcs-connector.exe'
$SoftwareZipGlob = 'mavlink-device-gcs-connector-*.zip'
$ChecksumFile = 'checksum.sha256'
$ConnectorYaml = 'connector.yaml'
$CaPem = 'ca.pem'
$ClientPem = 'client.pem'
$ClientKey = 'client.key'
$ExePath = Join-Path $BinDir $ExeName
$LogPrefix = '[mavlink-device-gcs-connector-install]'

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
        Die "Administrator required; re-run PowerShell as Administrator: .\install.ps1"
    }
}

function Get-PackagePath {
    param([Parameter(Mandatory = $true)][string]$Name)
    return (Join-Path $ScriptDir $Name)
}

function Find-SoftwareZip {
    $matches = @(Get-ChildItem -LiteralPath $ScriptDir -Filter $SoftwareZipGlob -File -ErrorAction SilentlyContinue)
    if ($matches.Count -eq 0) {
        Die "missing software archive matching $SoftwareZipGlob in $ScriptDir"
    }
    if ($matches.Count -gt 1) {
        Die ("expected exactly one software archive ($SoftwareZipGlob); found {0}" -f $matches.Count)
    }
    return $matches[0].FullName
}

function Require-InputFiles {
    $zipPath = Find-SoftwareZip
    $missing = New-Object System.Collections.Generic.List[string]
    foreach ($name in @($ChecksumFile, $ConnectorYaml, $CaPem, $ClientPem, $ClientKey)) {
        if (-not (Test-Path -LiteralPath (Get-PackagePath $name) -PathType Leaf)) {
            [void]$missing.Add($name)
        }
    }
    if ($missing.Count -gt 0) {
        Die ("missing required input file(s): {0}" -f ($missing -join ', '))
    }
    return $zipPath
}

function Read-ExpectedChecksum {
    param([Parameter(Mandatory = $true)][string]$Path)
    $line = Get-Content -LiteralPath $Path | Where-Object { $_.Trim() -ne '' } | Select-Object -First 1
    if ($null -eq $line) {
        Die "${ChecksumFile}: expected 64 hex chars (SHA-256)"
    }
    $raw = (($line -split '\s+')[0]).Trim()
    if ($raw -notmatch '^[0-9a-fA-F]{64}$') {
        Die "${ChecksumFile}: expected 64 hex chars (SHA-256)"
    }
    return $raw.ToLowerInvariant()
}

function Test-HostPort {
    param(
        [Parameter(Mandatory = $true)][string]$Field,
        [Parameter(Mandatory = $true)][string]$Value
    )
    $v = $Value.Trim()
    $idx = $v.LastIndexOf(':')
    if ($idx -lt 1 -or $idx -ge ($v.Length - 1)) {
        Die "connector.yaml: ${Field}: must be host:port"
    }
    $hostPart = $v.Substring(0, $idx)
    $portPart = $v.Substring($idx + 1)
    if ([string]::IsNullOrWhiteSpace($hostPart) -or [string]::IsNullOrWhiteSpace($portPart)) {
        Die "connector.yaml: ${Field}: must be host:port"
    }
    if ($hostPart.StartsWith('[') -and -not $hostPart.EndsWith(']')) {
        Die "connector.yaml: ${Field}: invalid host:port"
    }
}

function Read-ConnectorYamlMap {
    param([Parameter(Mandatory = $true)][string]$Path)
    $map = @{}
    foreach ($line in Get-Content -LiteralPath $Path) {
        if ($line -match '^\s*#' -or $line -match '^\s*$') { continue }
        if ($line -match '^\s+\S') { continue } # nested blocks (e.g. identifier) ignored
        if ($line -match '^(?<k>[A-Za-z0-9_]+):\s*(?<v>.*)$') {
            $val = $Matches['v'].Trim()
            if (($val.StartsWith('"') -and $val.EndsWith('"')) -or ($val.StartsWith("'") -and $val.EndsWith("'"))) {
                $val = $val.Substring(1, $val.Length - 2)
            }
            $map[$Matches['k']] = $val
        }
    }
    return $map
}

function Assert-ValidName {
    param(
        [Parameter(Mandatory = $true)][string]$Field,
        [Parameter(Mandatory = $true)][string]$Value
    )
    $n = [Text.Encoding]::UTF8.GetByteCount($Value)
    if ($n -lt 1 -or $n -gt 64) {
        Die "connector.yaml: ${Field}: length must be 1..64 bytes"
    }
}

function Validate-ConnectorYaml {
    $path = Get-PackagePath $ConnectorYaml
    Write-Log -Level INFO -Message "validating $ConnectorYaml"
    $doc = Read-ConnectorYamlMap -Path $path
    foreach ($key in @('router', 'server_name', 'ca_file', 'cert_file', 'key_file', 'id', 'device', 'listen')) {
        if (-not $doc.ContainsKey($key) -or [string]::IsNullOrWhiteSpace([string]$doc[$key])) {
            Die "connector.yaml: ${key}: required non-empty string"
        }
    }
    Test-HostPort -Field 'router' -Value ([string]$doc['router'])
    Test-HostPort -Field 'listen' -Value ([string]$doc['listen'])
    Assert-ValidName -Field 'id' -Value ([string]$doc['id'])
    Assert-ValidName -Field 'device' -Value ([string]$doc['device'])
    Write-Log -Level SUCCESS -Message 'connector.yaml ok'
    return $doc
}

function Import-PemCertificate {
    param(
        [Parameter(Mandatory = $true)][string]$Path,
        [Parameter(Mandatory = $true)][string]$Label
    )
    $raw = Get-Content -LiteralPath $Path -Raw
    if ($raw -notmatch '-----BEGIN CERTIFICATE-----') {
        Die "${Label}: not a PEM certificate"
    }
    $b64 = [regex]::Replace($raw, '-----BEGIN CERTIFICATE-----', '')
    $b64 = [regex]::Replace($b64, '-----END CERTIFICATE-----', '')
    $b64 = [regex]::Replace($b64, '\s', '')
    try {
        $bytes = [Convert]::FromBase64String($b64)
        return New-Object System.Security.Cryptography.X509Certificates.X509Certificate2(, $bytes)
    } catch {
        Die "${Label}: not a valid X.509 PEM certificate ($($_.Exception.Message))"
    }
}

function Assert-CertDates {
    param(
        [Parameter(Mandatory = $true)]$Cert,
        [Parameter(Mandatory = $true)][string]$Label
    )
    $now = Get-Date
    if ($now -lt $Cert.NotBefore) {
        Die "${Label}: certificate not yet valid (NotBefore in the future)"
    }
    if ($now -gt $Cert.NotAfter) {
        Die "${Label}: certificate expired (NotAfter in the past)"
    }
}

function Assert-PemPrivateKey {
    param([Parameter(Mandatory = $true)][string]$Path)
    if (-not (Test-Path -LiteralPath $Path -PathType Leaf) -or ((Get-Item -LiteralPath $Path).Length -le 0)) {
        Die "${ClientKey}: empty or missing"
    }
    $raw = Get-Content -LiteralPath $Path -Raw
    if ($raw -notmatch '-----BEGIN ([A-Z0-9 ]+)?PRIVATE KEY-----') {
        Die "${ClientKey}: not a PEM private key"
    }
    $openssl = Get-Command openssl -ErrorAction SilentlyContinue
    if ($null -ne $openssl) {
        & openssl pkey -in $Path -noout 2>$null | Out-Null
        if ($LASTEXITCODE -ne 0) {
            Die "${ClientKey}: not a valid PEM private key (openssl)"
        }
    }
}

function Validate-Certificates {
    Write-Log -Level INFO -Message 'validating certificates'
    $ca = Import-PemCertificate -Path (Get-PackagePath $CaPem) -Label $CaPem
    $client = Import-PemCertificate -Path (Get-PackagePath $ClientPem) -Label $ClientPem
    Assert-CertDates -Cert $ca -Label $CaPem
    Assert-CertDates -Cert $client -Label $ClientPem
    Assert-PemPrivateKey -Path (Get-PackagePath $ClientKey)

    $openssl = Get-Command openssl -ErrorAction SilentlyContinue
    if ($null -ne $openssl) {
        $certPub = & openssl x509 -in (Get-PackagePath $ClientPem) -pubkey -noout 2>$null
        $keyPub = & openssl pkey -in (Get-PackagePath $ClientKey) -pubout 2>$null
        if ($LASTEXITCODE -eq 0 -and $certPub -and $keyPub) {
            if (($certPub -join "`n") -ne ($keyPub -join "`n")) {
                Die "$ClientPem public key does not match $ClientKey"
            }
        }
    }
    Write-Log -Level SUCCESS -Message 'certificates ok'
}

function Validate-Checksum {
    param([Parameter(Mandatory = $true)][string]$ZipPath)
    Write-Log -Level INFO -Message "validating checksum against $ChecksumFile"
    $expected = Read-ExpectedChecksum -Path (Get-PackagePath $ChecksumFile)
    $actual = (Get-FileHash -LiteralPath $ZipPath -Algorithm SHA256).Hash.ToLowerInvariant()
    if ($actual -ne $expected) {
        Die "checksum mismatch: expected $expected, got $actual"
    }
    Write-Log -Level SUCCESS -Message 'checksum ok'
}

function Find-SoftwareExe {
    param([Parameter(Mandatory = $true)][string]$ExtractDir)
    $exes = @(Get-ChildItem -Path $ExtractDir -Recurse -Filter $ExeName -File -ErrorAction SilentlyContinue |
        Where-Object { $_.FullName -notmatch '\\__MACOSX\\' -and $_.Name -notlike '._*' })
    if ($exes.Count -eq 0) {
        Die "no $ExeName found inside software zip after extract"
    }
    if ($exes.Count -gt 1) {
        Die ("expected exactly one $ExeName inside software zip; found {0}" -f $exes.Count)
    }
    return $exes[0].FullName
}

function Expand-SoftwareZip {
    param(
        [Parameter(Mandatory = $true)][string]$ZipPath,
        [Parameter(Mandatory = $true)][string]$Dest
    )
    Write-Log -Level INFO -Message ("extracting {0}" -f [IO.Path]::GetFileName($ZipPath))
    New-Item -ItemType Directory -Force -Path $Dest | Out-Null
    try {
        Expand-Archive -LiteralPath $ZipPath -DestinationPath $Dest -Force
    } catch {
        Die ("failed to extract {0}: {1}" -f [IO.Path]::GetFileName($ZipPath), $_.Exception.Message)
    }
}

function Validate-All {
    $zipPath = Require-InputFiles
    Write-Log -Level INFO -Message ("validating zip archive: {0}" -f [IO.Path]::GetFileName($zipPath))
    $probe = Join-Path ([IO.Path]::GetTempPath()) ("mavlink-gcs-validate-" + [guid]::NewGuid().ToString('N'))
    try {
        Expand-SoftwareZip -ZipPath $zipPath -Dest $probe
        [void](Find-SoftwareExe -ExtractDir $probe)
        Write-Log -Level SUCCESS -Message 'zip contents ok (exe present)'
    } finally {
        if (Test-Path -LiteralPath $probe) {
            Remove-Item -LiteralPath $probe -Recurse -Force -ErrorAction SilentlyContinue
        }
    }
    Validate-Checksum -ZipPath $zipPath
    $yaml = Validate-ConnectorYaml
    Validate-Certificates
    return @{ ZipPath = $zipPath; Yaml = $yaml }
}

function Install-BinaryAndService {
    param([Parameter(Mandatory = $true)][string]$SourceExe)
    if (-not (Test-Path -LiteralPath $SourceExe -PathType Leaf)) {
        Die "source exe missing: $SourceExe"
    }
    Write-Log -Level INFO -Message "installing $ExeName to $ExePath"
    New-Item -ItemType Directory -Force -Path $BinDir | Out-Null
    New-Item -ItemType Directory -Force -Path $DataDir | Out-Null
    Copy-Item -Force -LiteralPath $SourceExe -Destination $ExePath

    # Quotes protect Program Files / ProgramData paths with spaces.
    $binPath = '"{0}" --config "{1}"' -f $ExePath, $LiveConfig
    $existing = Get-ConnectorService
    if ($null -eq $existing) {
        Write-Log -Level INFO -Message "creating Windows service $ServiceName"
        New-Service `
            -Name $ServiceName `
            -BinaryPathName $binPath `
            -DisplayName 'MAVLink Device GCS Connector' `
            -Description 'Bridges local Mission Planner TCP to the MAVLink device router over mTLS.' `
            -StartupType Automatic | Out-Null
        Write-Log -Level SUCCESS -Message "created service $ServiceName (Automatic)"
    } else {
        Write-Log -Level INFO -Message "updating Windows service $ServiceName binPath"
        $sc = Start-Process -FilePath sc.exe -ArgumentList @('config', $ServiceName, "binPath= $binPath", 'start= auto') -Wait -PassThru -NoNewWindow
        if ($sc.ExitCode -ne 0) {
            Die "sc.exe config failed with exit $($sc.ExitCode)"
        }
        Write-Log -Level SUCCESS -Message "updated service $ServiceName"
    }
}

function Get-ConnectorService {
    return Get-Service -Name $ServiceName -ErrorAction SilentlyContinue
}

function Assert-ServiceExists {
    $svc = Get-ConnectorService
    if ($null -eq $svc) {
        Die "Windows service $ServiceName not found; run Install first"
    }
    return $svc
}

function Test-ServiceRunning {
    $svc = Get-ConnectorService
    return ($null -ne $svc -and $svc.Status -eq 'Running')
}

function Set-CertAcl {
    param([Parameter(Mandatory = $true)][string]$Path)
    try {
        $acl = Get-Acl -LiteralPath $Path
        $acl.SetAccessRuleProtection($true, $false)
        @(
            'BUILTIN\Administrators',
            'NT AUTHORITY\SYSTEM'
        ) | ForEach-Object {
            $rule = New-Object System.Security.AccessControl.FileSystemAccessRule(
                $_, 'FullControl', 'ContainerInherit,ObjectInherit', 'None', 'Allow'
            )
            $acl.AddAccessRule($rule)
        }
        Set-Acl -LiteralPath $Path -AclObject $acl
    } catch {
        Write-Log -Level WARNING -Message ("could not tighten ACL on ${Path}: $($_.Exception.Message)")
    }
}

function Install-IdentityFiles {
    param([Parameter(Mandatory = $true)]$Yaml)
    Write-Log -Level INFO -Message "installing $ConnectorYaml to $LiveConfig"
    New-Item -ItemType Directory -Force -Path $DataDir | Out-Null
    Copy-Item -Force -LiteralPath (Get-PackagePath $ConnectorYaml) -Destination $LiveConfig

    $targets = @(
        @{ Src = $CaPem; Dst = [string]$Yaml['ca_file'] },
        @{ Src = $ClientPem; Dst = [string]$Yaml['cert_file'] },
        @{ Src = $ClientKey; Dst = [string]$Yaml['key_file'] }
    )
    foreach ($t in $targets) {
        $dir = Split-Path -Parent $t.Dst
        if ([string]::IsNullOrWhiteSpace($dir)) {
            Die "connector.yaml cert path invalid: $($t.Dst)"
        }
        Write-Log -Level INFO -Message ("installing {0} -> {1}" -f $t.Src, $t.Dst)
        New-Item -ItemType Directory -Force -Path $dir | Out-Null
        Copy-Item -Force -LiteralPath (Get-PackagePath $t.Src) -Destination $t.Dst
        Set-CertAcl -Path $dir
    }
}

function Invoke-Install {
    Require-Administrator
    Write-Log -Level INFO -Message 'starting Install'
    if (Test-ServiceRunning) {
        Die "service $ServiceName is Running; Stop it before Install"
    }

    # Order: extract exe from zip -> install binary/service -> Force yaml/certs -> Start.
    $validated = Validate-All
    $tmp = Join-Path ([IO.Path]::GetTempPath()) ("mavlink-gcs-install-" + [guid]::NewGuid().ToString('N'))
    try {
        Expand-SoftwareZip -ZipPath $validated.ZipPath -Dest $tmp
        $sourceExe = Find-SoftwareExe -ExtractDir $tmp
        Install-BinaryAndService -SourceExe $sourceExe
        Install-IdentityFiles -Yaml $validated.Yaml

        Write-Log -Level INFO -Message "starting service $ServiceName"
        Start-Service -Name $ServiceName
        $svc = Get-ConnectorService
        if ($null -eq $svc -or $svc.Status -ne 'Running') {
            Die "service $ServiceName is not Running after start; check Event Viewer (Application / System)"
        }
        Get-Service -Name $ServiceName | Format-List Name, Status, StartType | Out-String | Write-Host
        Write-Log -Level SUCCESS -Message 'Install complete'
    } catch {
        Write-Log -Level ERROR -Message ("Install failed: {0}" -f $_.Exception.Message)
        throw
    } finally {
        if (Test-Path -LiteralPath $tmp) {
            Remove-Item -LiteralPath $tmp -Recurse -Force -ErrorAction SilentlyContinue
        }
    }
}

function Invoke-Restart {
    Require-Administrator
    [void](Assert-ServiceExists)
    Write-Log -Level INFO -Message "restarting $ServiceName"
    Restart-Service -Name $ServiceName -Force
    Get-Service -Name $ServiceName | Format-List Name, Status, StartType | Out-String | Write-Host
    Write-Log -Level SUCCESS -Message 'restart complete'
}

function Invoke-Stop {
    Require-Administrator
    [void](Assert-ServiceExists)
    Write-Log -Level INFO -Message "stopping $ServiceName"
    Stop-Service -Name $ServiceName -Force
    Write-Log -Level SUCCESS -Message 'stop complete'
}

function Invoke-Logs {
    [void](Assert-ServiceExists)
    Write-Log -Level INFO -Message "showing recent Event Log entries for $ServiceName (Ctrl+C to return)"
    Write-Log -Level INFO -Message 'Sources: Application + System (Service Control Manager). Connector may also log via Windows Event Log.'
    try {
        while ($true) {
            $since = (Get-Date).AddMinutes(-30)
            $events = @()
            try {
                $events += @(Get-WinEvent -FilterHashtable @{ LogName = 'Application'; StartTime = $since } -ErrorAction SilentlyContinue |
                    Where-Object { $_.Message -match [regex]::Escape($ServiceName) -or $_.ProviderName -match 'mavlink' } |
                    Select-Object -First 30)
            } catch { }
            try {
                $events += @(Get-WinEvent -FilterHashtable @{ LogName = 'System'; StartTime = $since; ProviderName = 'Service Control Manager' } -ErrorAction SilentlyContinue |
                    Where-Object { $_.Message -match [regex]::Escape($ServiceName) } |
                    Select-Object -First 20)
            } catch { }
            Clear-Host
            Write-Log -Level INFO -Message ("service status: {0}" -f (Get-Service -Name $ServiceName).Status)
            if ($events.Count -eq 0) {
                Write-Log -Level WARNING -Message 'no matching Event Log entries in the last 30 minutes'
            } else {
                $events | Sort-Object TimeCreated -Descending | Select-Object -First 40 |
                    ForEach-Object {
                        $msg = if ($null -eq $_.Message) { '' } else { ($_.Message -replace '\s+', ' ') }
                        if ($msg.Length -gt 240) { $msg = $msg.Substring(0, 240) }
                        '{0:u} [{1}] {2}' -f $_.TimeCreated, $_.LevelDisplayName, $msg
                    } | Write-Host
            }
            Write-Host ''
            Write-Host 'Refreshing every 5s; Ctrl+C returns to menu...'
            Start-Sleep -Seconds 5
        }
    } catch {
        if ($_.Exception -is [System.Management.Automation.PipelineStoppedException] -or $_.FullyQualifiedErrorId -match 'PipelineStopped') {
            return
        }
        Write-Log -Level WARNING -Message ("logs viewer ended: {0}" -f $_.Exception.Message)
    }
}

function Show-Menu {
    Write-Host ''
    Write-Host "$ServiceName package menu"
    Write-Host '  1) Install'
    Write-Host '  2) Restart'
    Write-Host '  3) Logs'
    Write-Host '  4) Stop'
    Write-Host '  5) Exit'
}

function Main {
    Set-Location -LiteralPath $ScriptDir
    Write-Log -Level INFO -Message "script directory: $ScriptDir"
    while ($true) {
        Show-Menu
        $choice = Read-Host 'Select [1-5]'
        try {
            switch ($choice) {
                '1' { Invoke-Install }
                '2' { Invoke-Restart }
                '3' { Invoke-Logs }
                '4' { Invoke-Stop }
                '5' {
                    Write-Log -Level INFO -Message 'exit'
                    return
                }
                default { Write-Log -Level WARNING -Message "invalid choice: $choice" }
            }
        } catch {
            Write-Log -Level ERROR -Message $_.Exception.Message
        }
    }
}

Main
