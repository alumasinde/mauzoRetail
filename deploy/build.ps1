# build.ps1 — produce the single MauzoRetail binary.
#
#   .\deploy\build.ps1                  # binary for this machine  → backend/bin/MauzoRetail.exe
#   .\deploy\build.ps1 -Target linux    # binary for the VPS       → backend/bin/MauzoRetail
#   .\deploy\build.ps1 -SkipWeb         # rebuild Go only (static bundle already staged)
#
# The back-office SPA is embedded via go:embed — the resulting binary serves
# /api/* AND the web UI on the same port. Deploy = copy the file to the VPS,
# fill in .env, run it (see deploy/mauzoretail.service for systemd).
param(
    [string]$Target = "",          # GOOS: linux | windows | darwin (empty = host OS)
    [string]$Arch = "",            # GOARCH (empty = host arch / amd64 for linux)
    [switch]$SkipWeb               # skip pnpm build + copy (bundle already in static/)
)
$ErrorActionPreference = 'Stop'
$root = Split-Path $PSScriptRoot -Parent
$static = Join-Path $root 'backend\internal\webui\static'

if (-not $SkipWeb) {
    Write-Host "==> Building web SPA (frontend/apps/web)"
    Push-Location (Join-Path $root 'frontend')
    try { pnpm --filter web build } finally { Pop-Location }

    Write-Host "==> Staging bundle into backend/internal/webui/static"
    Get-ChildItem $static -Force |
        Where-Object { $_.Name -ne '.placeholder' } |
        Remove-Item -Recurse -Force
    Copy-Item (Join-Path $root 'frontend\apps\web\build\*') $static -Recurse -Force
}

$exe = if ($Target -eq 'windows' -or ($Target -eq '' -and $env:OS -eq 'Windows_NT')) { 'MauzoRetail.exe' } else { 'MauzoRetail' }
$out = Join-Path $root "backend\bin\$exe"
New-Item -ItemType Directory -Force (Join-Path $root 'backend\bin') | Out-Null

$env:CGO_ENABLED = '0'
if ($Target) { $env:GOOS = $Target }
if ($Arch)   { $env:GOARCH = $Arch } elseif ($Target -eq 'linux') { $env:GOARCH = 'amd64' }

$goos = if ($env:GOOS) { $env:GOOS } else { 'host' }
$goarch = if ($env:GOARCH) { $env:GOARCH } else { 'host' }
Write-Host "==> go build -> $out  (GOOS=$goos GOARCH=$goarch)"
Push-Location (Join-Path $root 'backend')
try {
    go build -buildvcs=false -trimpath -ldflags '-s -w' -o $out ./cmd/api
} finally { Pop-Location }

Write-Host "Done: $out"
Write-Host "Run it: set env vars (copy backend/.env.example -> .env next to the binary or export), then ./$exe"
