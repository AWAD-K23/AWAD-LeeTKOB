# Start LeeTKOB API, worker, and frontend directly on the host (no Docker app containers).
# Requires PostgreSQL to be running (e.g. `docker compose up -d` or a local Postgres on port 5433).
param(
    [switch]$NoWorker
)

$ErrorActionPreference = 'Stop'
$root = Split-Path -Parent $PSScriptRoot

if (-not (Test-Path -LiteralPath (Join-Path $root '.env'))) {
    throw "Missing .env at $root. Copy .env.example to .env and fill in your local settings first."
}

$npm = if (Get-Command 'npm.cmd' -ErrorAction SilentlyContinue) { 'npm.cmd' } else { 'npm' }
if (-not (Test-Path -LiteralPath (Join-Path $root 'frontend/node_modules'))) {
    Write-Host 'Installing frontend dependencies...'
    & $npm ci --prefix (Join-Path $root 'frontend')
    if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
}

$escapedRoot = $root.Replace("'", "''")

function Start-DevWindow {
    param(
        [string]$Title,
        [string]$Command
    )
    $script = "`$Host.UI.RawUI.WindowTitle = '$Title'; Set-Location -LiteralPath '$escapedRoot'; $Command"
    Start-Process -FilePath 'powershell.exe' -ArgumentList '-NoExit', '-Command', $script | Out-Null
    Write-Host "Started $Title"
}

Start-DevWindow -Title 'LeeTKOB API' -Command 'go -C backend run ./cmd/server'

if (-not $NoWorker) {
    Start-DevWindow -Title 'LeeTKOB Worker' -Command 'go -C backend run ./cmd/worker'
}

Start-DevWindow -Title 'LeeTKOB Frontend' -Command "$npm run dev --prefix frontend"

Write-Host ''
Write-Host 'All dev processes launched in separate windows.'
Write-Host 'Open: http://localhost:5173'
Write-Host 'Note: Make sure PostgreSQL is running (host port 5433). Close each window or press Ctrl+C to stop.'
