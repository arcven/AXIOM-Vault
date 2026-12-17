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

## Tools, advisory evidence and reproducibility
- [age CLI v1.4.0](https://github.com/FiloSottile/age/releases/tag/v1.4.0), built separately via `go install filippo.io/age/cmd/age@v1.4.0` and checked with `age --version`. For testing only. No upstream CLI or plugin is shipped.
- `go install golang.org/x/vuln/cmd/govulncheck@v1.11.0`. Go database timestamp reported by govulncheck -version was 2026-12-16 21:59:06 UTC. Source and binary checks both returned “No vulnerabilities found.” The [upstream plugin advisory](https://github.com/FiloSottile/age/security/advisories/GHSA-32gq-x56h-299c) applies before 1.2.1. This code does not use plugins. Scans only cover known entries and the analyzed build. They do not certify the OS, C# framework, toolchain or future security.
- [w64devkit 2.12.1](https://github.com/skeeto/w64devkit/releases/tag/v2.12.1), GCC 16.2.0, for Windows race testing only. Local archive matched the release digest 4b83a2d99084cd47a63d7845cfcf6cb21423a2b941ef59f7b17d152d82e3333a. The [Go race detector](https://go.dev/doc/articles/race_detector) requires a C compiler on this platform. Release CLI is pure Go.
- Framework64 v4.0.30319 csc.exe compiled the native x64 WinForms application with optimization and warnings as errors. Windows Forms file version 4.8.10001.0. [Common dialog options](https://learn.microsoft.com/en-us/windows/win32/api/shobjidl_core/ne-shobjidl_core-_fileopendialogoptions) cover recent-item and link behavior. The Windows file adapter uses [NtCreateFile](https://learn.microsoft.com/en-us/windows/win32/api/winternl/nf-winternl-ntcreatefile) and [FILE_RENAME_INFORMATION](https://learn.microsoft.com/en-us/windows-hardware/drivers/ddi/ntifs/ns-ntifs-_file_rename_information).
- `go version -m bin\axiom.exe` confirmed the four nonstandard Go dependencies listed above. Go checksums also cover upstream test dependencies c2sp.org/CCTV/age and x/term. Source licenses for the Go runtime and the four linked modules are in licenses/. No API keys or remote assets are required.
