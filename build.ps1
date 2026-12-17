$ErrorActionPreference = 'Stop'
Push-Location $PSScriptRoot
try {
    $compiler = Join-Path $env:windir 'Microsoft.NET\Framework64\v4.0.30319\csc.exe'
    New-Item -ItemType Directory -Force bin | Out-Null
    $saved = $env:CGO_ENABLED
    try {
        $env:CGO_ENABLED='0'
        go build -mod=readonly -buildvcs=false -trimpath -o bin\axiom.exe ./cmd/axiom
        if ($LASTEXITCODE) { throw 'Go build failed' }
    } finally { $env:CGO_ENABLED=$saved }
    & $compiler /nologo /target:winexe /platform:x64 /optimize+ /codepage:65001 /warnaserror+ /out:bin\AxiomVault.exe /r:System.Windows.Forms.dll /r:System.Drawing.dll desktop\Vault.cs desktop\Bridge.cs desktop\Dialog.cs
    if ($LASTEXITCODE) { throw 'Desktop build failed' }
} finally { Pop-Location }
