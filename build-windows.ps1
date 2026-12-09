[CmdletBinding()]
param()

$ErrorActionPreference = 'Stop'
if (-not $IsWindows) {
    throw 'Run this script from PowerShell 7 on Windows.'
}

Push-Location -LiteralPath $PSScriptRoot
try {
    go build -trimpath -ldflags '-H windowsgui' -o 'bin/packetsail.exe' ./cmd/packetsail
    if ($LASTEXITCODE -ne 0) {
        throw "PacketSail build failed with exit code $LASTEXITCODE."
    }
}
finally {
    Pop-Location
}
