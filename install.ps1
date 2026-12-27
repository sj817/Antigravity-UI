# Antigravity UI Manager for Windows x64. No administrator privileges required for per-user installs.
& {
    $ErrorActionPreference = 'Stop'
    if ($env:OS -ne 'Windows_NT' -or -not [Environment]::Is64BitOperatingSystem) {
        throw 'Windows x64 is required.'
    }

    $version = 'v1.0.0'
    $expected = 'fa40bc07e64d7e6fbb375575aa286ad541822f48ca92dbf6dd5b36a848f26c96'
    $name = 'AG-UI-windows-amd64.exe'
    $url = "https://github.com/sj817/Antigravity-UI/releases/download/$version/$name"
    $folder = Join-Path ([Environment]::GetFolderPath('LocalApplicationData')) "Antigravity-UI\$version"
    [void][IO.Directory]::CreateDirectory($folder)
    $exe = Join-Path $folder $name

    if (-not (Test-Path -LiteralPath $exe -PathType Leaf) -or (Get-FileHash -LiteralPath $exe -Algorithm SHA256).Hash -ne $expected) {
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
    if ((Get-FileHash -LiteralPath $exe -Algorithm SHA256).Hash -ne $expected) {
        throw 'Invalid manager executable.'
    }
    Write-Host 'Opening the local manager. Choose Install, Update or Uninstall there.'
    Start-Process -FilePath $exe -WorkingDirectory $folder -WindowStyle Hidden
}
