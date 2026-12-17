# Offline two-folder rehearsal. Run from the extracted project root.
$ErrorActionPreference = 'Stop'
$exe = (Resolve-Path .\bin\axiom.exe).Path
$lab = Join-Path $env:TEMP ("Axiom-" + [guid]::NewGuid().ToString("N"))
$r = Join-Path $lab 'recovery'
$s = Join-Path $lab 'sender'
New-Item -ItemType Directory -Path $r,$s | Out-Null
$trusted = & $exe init "$r\private.key" "$r\recipient.txt"
if ($LASTEXITCODE -ne 0) { throw 'Key creation failed' }
Copy-Item -LiteralPath "$r\recipient.txt" -Destination "$s\recipient.txt"
$seen = & $exe fingerprint "$s\recipient.txt"
if ($LASTEXITCODE -ne 0 -or $seen -cne $trusted) { throw 'Stop. Wrong recipient' }
$seen
Set-Content -LiteralPath "$s\story.txt" -Value 'An imaginary trip to Europa.'
& $exe seal "$s\story.txt" "$s\recipient.txt" $trusted "$s\story.age"
if ($LASTEXITCODE -ne 0) { throw 'Encryption failed' }
Copy-Item -LiteralPath "$s\story.age" -Destination "$r\story.age"
& $exe open "$r\story.age" "$r\private.key" "$r\restored.txt"
if ($LASTEXITCODE -ne 0) { throw 'Recovery failed' }
(Get-FileHash "$s\story.txt").Hash -ceq (Get-FileHash "$r\restored.txt").Hash
