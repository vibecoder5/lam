$ErrorActionPreference = 'Stop'

function Invoke-Git {
    & git @args
    if ($LASTEXITCODE -ne 0) {
        throw "git $args failed with exit code $LASTEXITCODE"
    }
}

$demo = New-Item -ItemType Directory -Path (
    Join-Path ([System.IO.Path]::GetTempPath()) "deprecatedcheck-$([guid]::NewGuid())"
)
$binary = Join-Path $demo.FullName 'deprecatedcheck.exe'
$repo = New-Item -ItemType Directory -Path (Join-Path $demo.FullName 'repo')

Push-Location (Join-Path $PSScriptRoot '..')
try {
    go build -o $binary ./cmd/deprecatedcheck
    if ($LASTEXITCODE -ne 0) { throw 'go build failed' }
} finally {
    Pop-Location
}

Push-Location $repo.FullName
try {
    Invoke-Git init --quiet
    Invoke-Git config user.name 'Deprecatedcheck Demo'
    Invoke-Git config user.email 'demo@example.com'
    Invoke-Git config commit.gpgsign false
    New-Item -ItemType Directory -Path legacy | Out-Null
    @'
// Package legacy contains the old API.
//
// Deprecated: Use the current API.
package legacy
'@ | Set-Content -Encoding ascii legacy/doc.go

    $api = @'
package example

// Deprecated: Use Current.
func Old() int { return 1 }

// Deprecated: Use CurrentOptions.
type OldOptions struct {
    Size int
}

// Deprecated: Use Current.
func (OldOptions) Value() int { return 1 }

func Current() int { return 1 }
'@
    $api | Set-Content -Encoding ascii api.go
    Invoke-Git add .
    Invoke-Git commit --quiet -m 'Add example API'
    Invoke-Git branch baseline

    $api.Replace('func Current() int { return 1 }', 'func Current() int { return 2 }') |
        Set-Content -Encoding ascii api.go
    Invoke-Git add .
    Invoke-Git commit --quiet -m 'Update current API'
    Write-Host 'Current API change (expected exit code 0)'
    & $binary -base baseline
    if ($LASTEXITCODE -ne 0) { throw "Expected exit code 0, got $LASTEXITCODE" }

    $changedAPI = Get-Content -Raw api.go
    $changedAPI = $changedAPI.Replace('func Old() int { return 1 }', 'func Old() int { return 2 }')
    $changedAPI = $changedAPI.Replace('Size int', 'Size string')
    $changedAPI.Replace('Value() int { return 1 }', 'Value() int { return 2 }') |
        Set-Content -Encoding ascii api.go
    'package legacy' | Set-Content -Encoding ascii legacy/extra.go
    Invoke-Git add .
    Invoke-Git commit --quiet -m 'Update deprecated API'
    Write-Host 'Deprecated API changes (expected exit code 1)'
    & $binary -base baseline
    if ($LASTEXITCODE -ne 1) { throw "Expected exit code 1, got $LASTEXITCODE" }
} finally {
    Pop-Location
    Write-Host "Demo repository: $($repo.FullName)"
}
