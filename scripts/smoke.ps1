# Starts the window with its control interface on a spare port, asks it what it
# shows, takes a screenshot, and stops it again — the "did the layout survive
# my change" check from docs/testing.md, in one command.
#
#   pwsh -File scripts/smoke.ps1
#   pwsh -File scripts/smoke.ps1 -Port 7444 -Keep
#
# APPDATA is pointed at a temporary folder, so the real hosts.json and
# settings.json are never touched. Needs a desktop session: the window is a
# real window.
param(
    [int]$Port = 7337,
    [int]$TimeoutSeconds = 90,
    [switch]$Keep
)

$ErrorActionPreference = 'Stop'
$root = Split-Path -Parent $PSScriptRoot
$work = Join-Path $root 'tmp_smoke'
$appdata = Join-Path $work 'appdata'
$exe = Join-Path $work 'sshterm.exe'
$shot = Join-Path $work 'smoke.png'
New-Item -ItemType Directory -Force $work, $appdata | Out-Null

$base = "http://127.0.0.1:$Port"
Write-Host "building…"
go build -o $exe ./cmd/sshterm
if ($LASTEXITCODE -ne 0) { throw "go build failed" }

$old = $env:APPDATA
$env:APPDATA = $appdata
$env:LOCALAPPDATA = $appdata
$proc = Start-Process -FilePath $exe -ArgumentList '-mcp', "127.0.0.1:$Port" -PassThru
$failed = $false
try {
    $up = $false
    $deadline = (Get-Date).AddSeconds($TimeoutSeconds)
    while ((Get-Date) -lt $deadline) {
        Start-Sleep -Milliseconds 250
        if ($proc.HasExited) { throw "the window exited with $($proc.ExitCode)" }
        try {
            $health = Invoke-RestMethod "$base/health" -TimeoutSec 2
            if ($health.ok) { $up = $true; break }
        } catch { }
    }
    if (-not $up) { throw "no /health after $TimeoutSeconds s" }
    Write-Host ("health: {0} tools" -f $health.tools)

    $tools = Invoke-RestMethod "$base/tools" -TimeoutSec 5
    Write-Host ("tools: {0}" -f $tools.tools.Count)

    $state = (Invoke-RestMethod "$base/call" -Method Post -ContentType 'application/json' `
            -Body '{"name":"ui.state","arguments":{}}' -TimeoutSec 20).result
    Write-Host ("panes: {0}  tabs: {1}  panel: {2}" -f `
            @($state.panes).Count, @($state.panes | ForEach-Object { $_.tabs }).Count, $state.panel.view)

    $cap = (Invoke-RestMethod "$base/call" -Method Post -ContentType 'application/json' `
            -Body ('{"name":"ui.capture","arguments":{"path":"' + ($shot -replace '\\', '\\\\') + '","window":"main"}}') `
            -TimeoutSec 30)
    if (-not $cap.ok) { throw "ui.capture: $($cap.error)" }
    $size = (Get-Item $shot).Length
    Write-Host ("capture: {0} ({1:N0} bytes)" -f $shot, $size)

    if (-not ($health.ok -and $tools.tools.Count -gt 0 -and $state.panes -and $size -gt 1000)) {
        throw "the window answered, but not with a picture of itself"
    }
    Write-Host "smoke: ok" -ForegroundColor Green
} catch {
    $failed = $true
    Write-Warning "smoke: $($_.Exception.Message)"
} finally {
    if (-not $proc.HasExited) { Stop-Process -Id $proc.Id -Force }
    $env:APPDATA = $old
    $env:LOCALAPPDATA = $old
    if (-not $Keep) {
        Remove-Item -Recurse -Force $appdata -ErrorAction SilentlyContinue
        Remove-Item -Force $exe -ErrorAction SilentlyContinue
    }
}
if ($failed) { exit 1 }
