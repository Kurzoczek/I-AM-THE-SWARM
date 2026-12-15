# Windows PowerShell 5.1 / PowerShell 7. Build the same pure-Go targets as build.yml.
# Installers, llama.cpp and the additional Android NDK ABIs are packaged by CI.
[CmdletBinding()]
param(
    [string[]] $Targets = @(
        'windows/amd64', 'windows/arm64', 'windows/386',
        'linux/amd64', 'linux/arm64', 'linux/arm', 'linux/386', 'linux/riscv64',
        'darwin/amd64', 'darwin/arm64', 'freebsd/amd64', 'freebsd/arm64', 'android/arm64'
    ),
    [string] $OutputDirectory,
    [switch] $CheckOnly
)
$ErrorActionPreference = 'Stop'
$root = Split-Path -Parent $PSScriptRoot
if (-not $OutputDirectory) {
    $stamp = Get-Date -Format 'yyyyMMdd-HHmmss-fff'
    $OutputDirectory = Join-Path (Split-Path -Parent $root) "Kompilacje\I-AM-THE-SWARM-$stamp"
}
$go = (Get-Command go -CommandType Application -ErrorAction Stop).Source
$old = @{}
foreach ($key in 'GOOS','GOARCH','GOARM','CGO_ENABLED') {
    $old[$key] = [Environment]::GetEnvironmentVariable($key,'Process')
}
if (-not $CheckOnly) {
    $OutputDirectory = (New-Item -ItemType Directory -Path $OutputDirectory).FullName
}
Push-Location -LiteralPath (Join-Path $root 'core')
try {
    $env:CGO_ENABLED = '0'
    $env:GOARM = '7'
    $utc = [DateTime]::UtcNow.ToString('yyyy-MM-ddTHH:mm:ssZ')
    foreach ($target in $Targets) {
        if ($target -notmatch '^(windows|linux|darwin|freebsd|android)/([a-z0-9]+)$') {
            throw "Unknown target: $target"
        }
        $env:GOOS = $Matches[1]
        $env:GOARCH = $Matches[2]
        Write-Output "Go $target"
        if ($CheckOnly) {
            & $go list -deps . | Out-Null
        } else {
            $name = 'swarm-' + $env:GOOS + '-' + $env:GOARCH
            if ($env:GOOS -eq 'windows') { $name += '.exe' }
            $outputFile = Join-Path $OutputDirectory $name
            & $go build -trimpath -ldflags "-s -w -X main.appBuildTime=$utc" -o $outputFile .
        }
        if ($LASTEXITCODE -ne 0) { throw "Go failed for $target (exit $LASTEXITCODE)" }
        if (-not $CheckOnly) {
            $digest = (Get-FileHash -LiteralPath $outputFile -Algorithm SHA256).Hash.ToLowerInvariant()
            Add-Content -LiteralPath (Join-Path $OutputDirectory 'SHA256SUMS.txt') -Value "$digest  $name" -Encoding ASCII
        }
    }
    if (-not $CheckOnly) { Write-Output "Output: $OutputDirectory" }
} finally {
    Pop-Location
    foreach ($key in $old.Keys) {
        [Environment]::SetEnvironmentVariable($key,$old[$key],'Process')
    }
}
