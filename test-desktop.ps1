param([string]$TestRoot = $env:TEMP)
$ErrorActionPreference = 'Stop'
Push-Location $PSScriptRoot
try {
    $trial = Join-Path $TestRoot ("axiom-ui-" + [Guid]::NewGuid().ToString("N"))
    New-Item -ItemType Directory $trial | Out-Null
    Copy-Item bin\AxiomVault.exe,bin\axiom.exe -Destination $trial
    $compiler = Join-Path $env:windir 'Microsoft.NET\Framework64\v4.0.30319\csc.exe'
    & $compiler /nologo /target:exe /platform:x64 /codepage:65001 "/out:$trial\Smoke.exe" /r:bin\AxiomVault.exe /r:System.Drawing.dll /r:System.Windows.Forms.dll desktop\tests\Smoke.cs
    if ($LASTEXITCODE) { throw 'UI test build failed' }
    & "$trial\Smoke.exe" $trial
    if ($LASTEXITCODE) { throw 'UI test failed' }
    Write-Output 'Synthetic files and test screenshots are in the new axiom-ui folder under the test root.'
} finally { Pop-Location }
