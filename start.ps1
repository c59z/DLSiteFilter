[CmdletBinding()]
param(
    [switch]$Docker,
    [switch]$NoBuild
)

$ErrorActionPreference = 'Stop'

function Wait-DLFilterWeb {
    param([string]$Url, [System.Diagnostics.Process]$Process)

    $deadline = [DateTime]::UtcNow.AddSeconds(25)
    do {
        if ($Process -and $Process.HasExited) {
            $detail = Get-Content -LiteralPath 'bin/startup.err' -Tail 5
            throw "Server exited during startup. $detail"
        }
        try {
            $info = Invoke-RestMethod -Uri "$Url/api/info" -TimeoutSec 3
            if ($info.state -eq 'success') {
                Write-Host "DLSiteFilter ready: $Url/ ($($info.length) works)"
                return
            }
        } catch {
            Write-Verbose $_.Exception.Message
        }
        Start-Sleep -Milliseconds 300
    } while ([DateTime]::UtcNow -lt $deadline)
    throw "Readiness check failed: $Url/api/info"
}

Push-Location -LiteralPath $PSScriptRoot
try {
    if ($Docker) {
        if (-not $NoBuild) {
            & docker compose build bootstrap
            if ($LASTEXITCODE -ne 0) { throw 'Database helper build failed.' }
        }
        & docker compose run --rm --no-deps bootstrap
        if ($LASTEXITCODE -ne 0) { throw 'Database initialization failed.' }
        $composeArgs = @('compose', 'up', '-d')
        if ($NoBuild) { $composeArgs += '--no-build' } else { $composeArgs += '--build' }
        & docker @composeArgs
        if ($LASTEXITCODE -ne 0) { throw 'Docker Compose startup failed.' }
        $binding = & docker compose port server 8080
        if ($LASTEXITCODE -ne 0 -or -not $binding) { throw 'Unable to detect the published port.' }
        Wait-DLFilterWeb -Url "http://$binding"
        return
    }

    $exe = Join-Path $PSScriptRoot 'bin\dlsitefilter.exe'
    $stateFile = Join-Path $PSScriptRoot 'bin\server.json'
    if (Test-Path -LiteralPath $stateFile) {
        $state = Get-Content -LiteralPath $stateFile -Raw | ConvertFrom-Json
        $running = Get-Process -Id $state.id -ErrorAction SilentlyContinue
        if ($running -and $running.Path -eq $exe -and
            $running.StartTime.ToUniversalTime().Ticks.ToString() -eq $state.started) {
            Write-Host "Already running: $($state.url)/ (PID $($running.Id))"
            return
        }
    }

    New-Item -ItemType Directory -Path 'bin' -Force | Out-Null
    if (-not $NoBuild) {
        Push-Location -LiteralPath 'web'
        try {
            if (-not (Test-Path -LiteralPath 'node_modules/.bin/vite.cmd') -or
                (Get-Item 'package-lock.json').LastWriteTimeUtc -gt (Get-Item 'node_modules/.package-lock.json' -ErrorAction SilentlyContinue).LastWriteTimeUtc) {
                & npm.cmd ci --no-fund --no-audit
                if ($LASTEXITCODE -ne 0) { throw 'Frontend dependency installation failed.' }
            }
            & npm.cmd run build
            if ($LASTEXITCODE -ne 0) { throw 'Frontend build failed.' }
        } finally {
            Pop-Location
        }
        & go build -o $exe ./cmd/server
        if ($LASTEXITCODE -ne 0) { throw 'Go build failed.' }
    }
    if (-not (Test-Path -LiteralPath $exe)) { throw 'Run start.ps1 without -NoBuild first.' }
    if (-not (Test-Path -LiteralPath 'web/dist/index.html')) { throw 'Build web assets with start.ps1 first.' }

    $options = @{
        FilePath = $exe
        WorkingDirectory = $PSScriptRoot
        WindowStyle = 'Hidden'
        RedirectStandardError = Join-Path $PSScriptRoot 'bin/startup.err'
        RedirectStandardOutput = Join-Path $PSScriptRoot 'bin/console.log'
        PassThru = $true
    }
    $server = Start-Process @options
    try {
        # Discover the effective listener, including DLSITE_ADDR overrides.
        $deadline = [DateTime]::UtcNow.AddSeconds(20)
        do {
            if ($server.HasExited) {
                $detail = Get-Content -LiteralPath 'bin/startup.err' -Tail 5
                throw "Server exited during startup. $detail"
            }
            $listener = Get-NetTCPConnection -State Listen -OwningProcess $server.Id -ErrorAction SilentlyContinue |
                Select-Object -First 1
            if ($listener) { break }
            Start-Sleep -Milliseconds 250
        } while ([DateTime]::UtcNow -lt $deadline)
        if (-not $listener) { throw 'Server did not open a listening port.' }

        $address = $listener.LocalAddress
        if ($address -in @('0.0.0.0', '::')) { $address = '127.0.0.1' }
        $url = [System.UriBuilder]::new('http', $address, $listener.LocalPort).Uri.GetLeftPart('Authority')
        Wait-DLFilterWeb -Url $url -Process $server
        @{
            id = $server.Id
            started = $server.StartTime.ToUniversalTime().Ticks.ToString()
            url = $url
        } | ConvertTo-Json | Set-Content -LiteralPath $stateFile -Encoding Ascii
    } catch {
        if (-not $server.HasExited) { Stop-Process -InputObject $server }
        throw
    }
} finally {
    Pop-Location
}
