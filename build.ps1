$ErrorActionPreference = 'Stop'
Push-Location $PSScriptRoot
try {
    $out = Join-Path $PWD 'dist\payload'
    $plugin = Join-Path $out 'BepInEx\plugins\OverlordAWACS'
    New-Item -ItemType Directory -Force $plugin | Out-Null
    $exe = Join-Path $plugin Overlord-AWACS.exe
    Push-Location companion
    try {
        $env:GOOS='windows'; $env:GOARCH='amd64'; $env:CGO_ENABLED='0'
        & go build -buildvcs=false -trimpath '-ldflags=-H windowsgui' -o $exe .
        if ($LASTEXITCODE -ne 0) { throw 'Go build failed' }
    } finally { Pop-Location }
    Copy-Item upstream/radar-data-export/RadarDataExportMod.dll $plugin
    Copy-Item upstream/radar-data-export/LICENSE (Join-Path $plugin 'LICENSE-Radar-Data-Export.txt')
    Copy-Item README.md $out
    Compress-Archive -Path "$out\*" -DestinationPath 'dist\Overlord-AWACS-v0.2.2-Windows.zip' -Force
} finally { Pop-Location }
