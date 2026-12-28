[CmdletBinding()]
param([switch]$Docker)

$ErrorActionPreference = 'Stop'

Push-Location -LiteralPath $PSScriptRoot
try {
    if ($Docker) {
        & docker compose stop sync server
        if ($LASTEXITCODE -ne 0) { throw 'Docker Compose stop failed.' }
        return
    }

    $stateFile = Join-Path $PSScriptRoot 'bin\server.json'
    $exe = Join-Path $PSScriptRoot 'bin\dlsitefilter.exe'
    if (-not (Test-Path -LiteralPath $stateFile)) {
        Write-Host 'No local server started by start.ps1.'
        return
    }

    $state = Get-Content -LiteralPath $stateFile -Raw | ConvertFrom-Json
    $server = Get-Process -Id $state.id -ErrorAction SilentlyContinue
    if (-not $server) {
        Write-Host 'Server already stopped.'
    } elseif ($server.Path -ne $exe -or
              $server.StartTime.ToUniversalTime().Ticks.ToString() -ne $state.started) {
        throw 'Process identity changed. No process was stopped.'
    } else {
        Stop-Process -InputObject $server
        if (-not $server.WaitForExit(10000)) { throw 'Server did not exit within 10 seconds.' }
        Write-Host "DLSiteFilter stopped (PID $($server.Id))."
    }
    Remove-Item -LiteralPath $stateFile
} finally {
    Pop-Location
}
