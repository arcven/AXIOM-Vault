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
 
## Storage rules and failure handling
Use regular, single-link files in existing user-owned private folders on a local NTFS drive. Inputs and the immediate parent must belong to the current user. No UNC, device names, substituted drives, network shares, alternate streams, reparse points (including junctions), parent traversal or drive-root outputs. Non-Windows storage fails closed. A local folder can still sync externally. The app cannot reliably detect all sync services.

Files are opened by component relative to pinned Windows handles. A new restricted sibling named .axiom-<random>.tmp is created with a protected DACL granting only the current user full control. The owner and exact ACL are checked by handle. Recovery requires that same ACL on the key. A copy made with inherited permissions may be refused. Never relax permissions to make recovery work. Test the backup on the intended recovery machine, including account/SID and ACL preservation. A different account requires an independently secured transfer and correct ownership and permissions.

Streaming uses age's bounded parser and chunks. The destination appears only after authenticated EOF for recovery or successful encryption finalization, flush and writer close. NTFS handle-relative rename with replacement disabled is the decision point. Collisions fail, even after staging starts. Cleanup marks the app-created object by handle. A close error after publication can still leave a complete file. Two-file key creation is not a transaction. A late public export failure may leave the protected private file. Check both results and use fresh names for another attempt.

Crashes can leave restricted temporary files containing plaintext or key material. Treat these as sensitive. Review only your own leftover files after confirming no operation is active. The app never sweeps folders, erases originals or guarantees durable writes across power loss or secure deletion. See the threat model for residual copies.

## Desktop
Open bin\AxiomVault.exe beside bin\axiom.exe in a trusted extracted folder. Choose **Practice round** first. It generates a throwaway identity and sample in memory, performs real encryption, then authenticates and compares recovered bytes. “Recovery tested” applies only to this generated sample. It says nothing about your own key or backups.

1. **Create recovery key** on the trusted recovery machine. Pick two unused names, private first. Copy only the public file to the sender. Communicate the full displayed SHA-256 independently.
2. **Protect a file** on the sender. Choose original, public recipient and a new archive name. Compare all 64 hex digits independently before ticking the box. Encryption success alone does not prove recovery.
3. **Recover a file** on the recovery machine. Choose archive, private file, then a new output name. Compare with your original through a trusted process. Never assume the sender is genuine just because the file decrypted.

Ctrl+1 through Ctrl+4 switch tasks. Use Tab, Shift+Tab, Space and Enter on standard controls. Escape or Clear drops current selections while idle. Cancel in a dialog leaves the form unchanged. Narrow windows have a scroll bar. To inspect a long selected path use the read-only text field and Home/End. There is no mid-operation cancellation. Let active work finish.

Windows Forms launches only the sibling CLI with a fixed switch, passing a single bounded request over redirected standard input. No browser, navigation, HTTP listener, shell invocation, saved settings, telemetry or runtime service. The native UI sees paths and public fingerprints. The helper handles file contents and key bytes. Both executables and their directory must be trusted. A fresh dialog GUID and the no-recent-documents option reduce history. Windows can still retain paths and may reject clearing its own dialog data.
