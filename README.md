# AXIOM Vault
**Experimental • Windows 11 x64 • never use for the only copy of important data.** A compromised computer can see your private key and plaintext. Losing the last key can make recovery impossible. Use fictional files. No cloud account or API key is needed.

## Five minutes with PowerShell
Run from the extracted project folder in PowerShell 7. Use a local, unsynced NTFS temp directory that you own. This example leaves a new practice folder in $lab. Each invocation is a separate process. The two folders model two computers on one host and provide no isolation. The public fingerprint should be the only key-related text printed.

```powershell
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
```

True means the two SHA-256 file hashes agree. For real separation the owner would communicate the trusted fingerprint independently, for example by reading it in person. The demo keeps it in one shell for convenience. A fingerprint on the same untrusted drive as the public file provides no assurance. The automated integration test compares bytes directly.

## What each command does
- **init PRIVATE PUBLIC** creates two new files and prints the public fingerprint. The private identity is **unencrypted at rest** with a protected user-only Windows ACL. Backups have the same power. Keep it on the trusted recovery machine, outside source trees and synced folders. A removable drive is offline only while disconnected. Never pass a key value as an argument.
- **fingerprint PUBLIC** accepts a single canonical hybrid public line with optional LF or CRLF. It prints 64 lowercase hex characters encoding SHA-256 of the exact UTF-8 bytes of HybridRecipient.String(), without a newline. No comments, extra lines, key bundles or legacy keys.
- **seal INPUT PUBLIC VERIFIED_SHA256 OUTPUT** requires that independently verified digest. One selected recipient, one new binary age archive. The sender needs only the public file. Additional ordinary recipients would each give a separate way to decrypt.
- **open ARCHIVE PRIVATE OUTPUT** requires the restricted identity and a new name. No preview, auto-open or key cache. Authentication detects damage, but a different valid archive can decrypt. It gives no proof of who sent it or whether it is current.

Do not select the key as your source. The app blocks its own private key prefix as an accident check. It cannot identify secrets hidden in arbitrary files. A shell can retain paths. Use dedicated folders with no other writers. Read [the threat model](THREAT_MODEL.md) before testing.
