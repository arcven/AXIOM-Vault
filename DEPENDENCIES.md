# Dependency inventory

Development machine • Windows 11 build 26300, x64, NTFS, PowerShell 7.7.0, Git 2.54.0.windows.1. Go 1.27.5 windows/amd64 was unpacked in the workspace after its ZIP matched SHA-256 d32fac0b088b92c35df5c230fd5e8a71f3b68c5196c5c53dd349cbcb989e1847 from the [Go download feed](https://go.dev/dl/?mode=json). No system installation needed.

| Component | Pin | Scope |
|---|---|---|
| [filippo.io/age](https://pkg.go.dev/filippo.io/age@v1.4.0) | v1.4.0 | File format, native HybridIdentity and HybridRecipient, authenticated streaming |
| filippo.io/hpke | v0.4.0 | Hybrid KEM dependency of age |
| golang.org/x/crypto | v0.62.0 | Go cryptography support via age |
| golang.org/x/sys | v0.51.0 | Windows handle, ACL and filesystem calls |
| [Windows Forms](https://learn.microsoft.com/en-us/dotnet/desktop/winforms/overview/) | .NET Framework 4.8.1, host release 534296 | OS-serviced controls, no browser or server. Use Windows Update for servicing. |

Verified [upstream release](https://github.com/FiloSottile/age/releases/tag/v1.4.0), Go proxy @latest and go doc. The implementation of pq.go uses MLKEM768X25519. No plugin, passphrase or legacy fallback. Dependencies are pinned in go.mod with Go checksums in go.sum. x/crypto and x/sys advanced from age's minimums to the current releases during setup. go list -m all can include modules used by upstream tests and tools, beyond linked runtime code.
