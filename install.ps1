# Antigravity UI Manager for Windows x64. No administrator privileges required for per-user installs.
# One-click upgrade for legacy installs: .\install.ps1 -Upgrade  (or $env:AG_UI_UPGRADE=1 before irm ... | iex)
param(
    [Alias('Update')]
    [switch]$Upgrade,
    [switch]$NoWait,
    [string]$App = ''
)

$ErrorActionPreference = 'Stop'
if ($env:OS -ne 'Windows_NT' -or -not [Environment]::Is64BitOperatingSystem) {
    throw 'Windows x64 is required.'
}

$version = 'v1.1.0'
$expected = 'ca5f9085632aff9f10645c27f8799d2179049323f5e1a01613bea2361170f4e1'
$name = 'AG-UI-windows-amd64.exe'
    $url = "https://github.com/sj817/Antigravity-UI/releases/download/$version/$name"
$folder = Join-Path ([Environment]::GetFolderPath('LocalApplicationData')) "Antigravity-UI\$version"
[void][IO.Directory]::CreateDirectory($folder)
$exe = Join-Path $folder $name
$localDist = if ($PSScriptRoot) { Join-Path $PSScriptRoot "dist\$name" } else { '' }

if (-not (Test-Path -LiteralPath $exe -PathType Leaf) -or (Get-FileHash -LiteralPath $exe -Algorithm SHA256).Hash -ne $expected) {
    if ($localDist -and (Test-Path -LiteralPath $localDist -PathType Leaf) -and (Get-FileHash -LiteralPath $localDist -Algorithm SHA256).Hash -eq $expected) {
        Copy-Item -LiteralPath $localDist -Destination $exe -Force
    } else {
        $partial = Join-Path $folder ([Guid]::NewGuid().ToString() + '.part')
        try {
            Write-Host "Downloading Antigravity UI $version..."
            Invoke-WebRequest -UseBasicParsing -Uri $url -OutFile $partial
            if ((Get-FileHash -LiteralPath $partial -Algorithm SHA256).Hash -ne $expected) {
                throw 'SHA-256 mismatch. Download rejected.'
            }
            Move-Item -LiteralPath $partial -Destination $exe -Force
        } finally {
            if (Test-Path -LiteralPath $partial) { Remove-Item -LiteralPath $partial -Force }
        }
    }
}
if ((Get-FileHash -LiteralPath $exe -Algorithm SHA256).Hash -ne $expected) {
    throw 'Invalid manager executable.'
}

function Invoke-AgCli([string[]]$CliArgs, [switch]$Stream) {
    $psi = [Diagnostics.ProcessStartInfo]::new($exe)
    $quoted = foreach ($a in $CliArgs) {
        if ($a -match '[\s"]') { '"' + ($a -replace '"', '\"') + '"' } else { $a }
    }
    $psi.Arguments = ($quoted -join ' ')
    $psi.WorkingDirectory = $folder
    $psi.UseShellExecute = $false
    $psi.CreateNoWindow = $true
    $psi.RedirectStandardOutput = $true
    $psi.RedirectStandardError = $true
    $psi.StandardOutputEncoding = [Text.Encoding]::UTF8
    $psi.StandardErrorEncoding = [Text.Encoding]::UTF8
    $proc = [Diagnostics.Process]::Start($psi)
    $lines = [Collections.Generic.List[string]]::new()
    while (-not $proc.StandardOutput.EndOfStream) {
        $line = $proc.StandardOutput.ReadLine()
        if ($null -ne $line) {
            $lines.Add($line)
            if ($Stream -and $line.Trim()) { Write-Host $line }
        }
    }
    $errText = $proc.StandardError.ReadToEnd().Trim()
    $proc.WaitForExit()
    return [pscustomobject]@{
        ExitCode = $proc.ExitCode
        StdOut   = ($lines -join "`n").Trim()
        StdErr   = $errText
    }
}

$doUpgrade = $Upgrade.IsPresent -or ($env:AG_UI_UPGRADE -in @('1', 'true', 'yes'))
if ($doUpgrade) {
    $cliArgs = @('-action', 'upgrade')
    if (-not $NoWait) { $cliArgs += '-wait' }
    if ($App) { $cliArgs += @('-app', $App) }
    Write-Host "Running one-click upgrade (Antigravity UI $version + Model Routing Guard)..."
    $res = Invoke-AgCli -CliArgs $cliArgs -Stream
    if ($res.ExitCode -ne 0) {
        throw $(if ($res.StdErr) { $res.StdErr } elseif ($res.StdOut) { $res.StdOut } else { "Upgrade failed with exit code $($res.ExitCode)." })
    }
    return
}

$scanArgs = @('-action', 'scan')
if ($App) { $scanArgs += @('-app', $App) }
$scanRes = Invoke-AgCli -CliArgs $scanArgs
if ($scanRes.ExitCode -eq 0 -and $scanRes.StdOut) {
    try {
        $targets = ConvertFrom-Json -InputObject $scanRes.StdOut
        $upgradable = @($targets | Where-Object { $_.Install -and $_.Remove })
        if ($upgradable.Count -gt 0) {
            Write-Host "Detected legacy patch ($($upgradable[0].Root)). Click '更新补丁' in the manager for one-click upgrade, or run '.\install.ps1 -Upgrade'."
        }
    } catch {}
}

Write-Host 'Opening the local manager. Choose Install, Update or Uninstall there.'
Start-Process -FilePath $exe -WorkingDirectory $folder -WindowStyle Hidden
