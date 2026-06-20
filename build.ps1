<#
.SYNOPSIS
    OpsLite cross-compile script
.DESCRIPTION
    Build for multiple platforms. Default: win64, linux64
.EXAMPLE
    .\build.ps1
    .\build.ps1 -All
    .\build.ps1 -Platforms "win64,linuxarm64"
#>

param(
    [string]$Platforms = "win64,linux64",
    [string]$OutputDir = "dist",
    [string]$Version = "",
    [switch]$All,
    [switch]$Clean,
    [switch]$Help
)

$ErrorActionPreference = "Stop"

$PlatformMap = @{
    "win64"      = @{ GOOS = "windows"; GOARCH = "amd64"; Suffix = ".exe" }
    "win32"      = @{ GOOS = "windows"; GOARCH = "386";   Suffix = ".exe" }
    "winarm64"   = @{ GOOS = "windows"; GOARCH = "arm64"; Suffix = ".exe" }
    "linux64"    = @{ GOOS = "linux";   GOARCH = "amd64"; Suffix = "" }
    "linux32"    = @{ GOOS = "linux";   GOARCH = "386";   Suffix = "" }
    "linuxarm64" = @{ GOOS = "linux";   GOARCH = "arm64"; Suffix = "" }
    "linuxarm"   = @{ GOOS = "linux";   GOARCH = "arm";   Suffix = "" }
    "mac64"      = @{ GOOS = "darwin";  GOARCH = "amd64"; Suffix = "" }
    "macarm64"   = @{ GOOS = "darwin";  GOARCH = "arm64"; Suffix = "" }
    "mac386"     = @{ GOOS = "darwin";  GOARCH = "386";   Suffix = "" }
}

function Show-Help {
    Write-Host "OpsLite Cross-Compile Script"
    Write-Host ""
    Write-Host "Usage:"
    Write-Host "  .\build.ps1 [options]"
    Write-Host ""
    Write-Host "Options:"
    Write-Host "  -Platforms <list>   Comma-separated platforms (default: win64,linux64)"
    Write-Host "  -All                Build all supported platforms"
    Write-Host "  -OutputDir <dir>    Output directory (default: dist)"
    Write-Host "  -Version <ver>      Version string for filename"
    Write-Host "  -Clean              Clean output dir before build"
    Write-Host "  -Help               Show this help"
    Write-Host ""
    Write-Host "Platforms:"
    Write-Host "  win64, win32, winarm64          Windows x64/x86/ARM64"
    Write-Host "  linux64, linux32, linuxarm64, linuxarm  Linux x64/x86/ARM64/ARM"
    Write-Host "  mac64, macarm64, mac386         macOS x64/ARM64/x86"
    Write-Host ""
    Write-Host "Examples:"
    Write-Host "  .\build.ps1"
    Write-Host "  .\build.ps1 -All"
    Write-Host "  .\build.ps1 -Platforms 'win64,linux64,linuxarm64'"
    Write-Host "  .\build.ps1 -All -Version '1.0.0' -Clean"
}

function Test-Command {
    param([string]$Command)
    $null -ne (Get-Command $Command -ErrorAction SilentlyContinue)
}

function Build-Frontend {
    Write-Host ""
    Write-Host "[1/4] Building frontend..." -ForegroundColor Cyan

    if (-not (Test-Path "web\node_modules")) {
        Write-Host "  Installing npm dependencies..." -ForegroundColor Gray
        Push-Location web
        npm install
        Pop-Location
    }

    Push-Location web
    npm run build
    Pop-Location

    if (-not (Test-Path "web\dist\index.html")) {
        Write-Host "  [ERROR] Frontend build failed" -ForegroundColor Red
        exit 1
    }

    Write-Host "  Frontend build OK" -ForegroundColor Green
}

function Build-Binary {
    param(
        [string]$GOOS,
        [string]$GOARCH,
        [string]$Suffix,
        [string]$Ver
    )

    $Env:GOOS = $GOOS
    $Env:GOARCH = $GOARCH
    $Env:CGO_ENABLED = "0"

    $outputName = "opslite-$GOOS-$GOARCH$Suffix"
    if ($Ver) {
        $outputName = "opslite-$Ver-$GOOS-$GOARCH$Suffix"
    }

    $outputPath = Join-Path $OutputDir $outputName

    Write-Host "  $GOOS/$GOARCH -> $outputName" -ForegroundColor Gray -NoNewline

    $ldflags = "-s -w"
    if ($Ver) {
        $ldflags += " -X main.version=$Ver"
    }

    go build -ldflags="$ldflags" -o $outputPath . 2>&1 | Out-Null

    if ($LASTEXITCODE -ne 0) {
        Write-Host " FAIL" -ForegroundColor Red
        return $false
    }

    $size = (Get-Item $outputPath).Length / 1MB
    Write-Host (" OK ({0:N1} MB)" -f $size) -ForegroundColor Green
    return $true
}

if ($Help) {
    Show-Help
    exit 0
}

Write-Host "========================================" -ForegroundColor Cyan
Write-Host "  OpsLite Cross-Compile" -ForegroundColor Cyan
Write-Host "========================================" -ForegroundColor Cyan

if (-not (Test-Command "go")) {
    Write-Host "[ERROR] go not found" -ForegroundColor Red
    exit 1
}

if (-not (Test-Command "node")) {
    Write-Host "[ERROR] node not found" -ForegroundColor Red
    exit 1
}

if ($Clean -and (Test-Path $OutputDir)) {
    Write-Host ""
    Write-Host "Cleaning output directory..." -ForegroundColor Yellow
    Remove-Item -Recurse -Force $OutputDir
}

if (-not (Test-Path $OutputDir)) {
    New-Item -ItemType Directory -Path $OutputDir | Out-Null
}

$targets = @()
if ($All -or $Platforms -eq "all") {
    $targets = $PlatformMap.Keys | Sort-Object
} else {
    foreach ($p in ($Platforms -split ",")) {
        $p = $p.Trim().ToLower()
        if ($PlatformMap.ContainsKey($p)) {
            $targets += $p
        } else {
            Write-Host "[WARN] Unknown platform: $p, skipped" -ForegroundColor Yellow
        }
    }
}

if ($targets.Count -eq 0) {
    Write-Host "[ERROR] No valid build targets" -ForegroundColor Red
    exit 1
}

Write-Host ""
Write-Host "Targets: $($targets -join ', ')" -ForegroundColor White

Build-Frontend

Write-Host ""
Write-Host "[2/4] Copying configs..." -ForegroundColor Cyan

if (Test-Path "configs") {
    $configDest = Join-Path $OutputDir "configs"
    if (-not (Test-Path $configDest)) {
        New-Item -ItemType Directory -Path $configDest | Out-Null
    }
    Copy-Item -Path "configs\*" -Destination $configDest -Recurse -Force
    Write-Host "  configs/ -> $configDest" -ForegroundColor Green
} else {
    Write-Host "  [WARN] configs/ not found, skipped" -ForegroundColor Yellow
}

Write-Host ""
Write-Host "[3/4] Building Go binaries..." -ForegroundColor Cyan

$successCount = 0
$failCount = 0

foreach ($target in $targets) {
    $platform = $PlatformMap[$target]
    $result = Build-Binary -GOOS $platform.GOOS -GOARCH $platform.GOARCH -Suffix $platform.Suffix -Ver $Version
    if ($result) {
        $successCount++
    } else {
        $failCount++
    }
}

Write-Host ""
Write-Host "[4/4] Result" -ForegroundColor Cyan
Write-Host "  Success: $successCount" -ForegroundColor Green
if ($failCount -gt 0) {
    Write-Host "  Failed: $failCount" -ForegroundColor Red
}

Write-Host ""
Write-Host "Output: $(Resolve-Path $OutputDir)" -ForegroundColor White
Write-Host "========================================" -ForegroundColor Cyan
