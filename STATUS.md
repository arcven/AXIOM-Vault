# Development log • AXIOM Vault
Local work on Windows 11, 17 December 2026. All fixtures generated. Commands below use project-relative names or omit transient workspace prefixes. No secret values recorded.

## 1 • Boundaries defined
Read the entire supplied prompt with Get-Content -Raw. Get-ChildItem -Force -Recurse and git status --short found empty work and outputs folders, no repository or local instructions. Get-Command, Get-Volume and Get-CimInstance showed Windows 11 x64, local NTFS, Git, PowerShell 7.7 and the Framework compiler. Go, age, GCC and govulncheck absent on PATH. Reviewed the six primary references. Wrote THREAT_MODEL.md before application code. Next, isolate build tools and pin dependencies.

## 2 • Reproducible project
go version reported go1.27.5 windows/amd64. Checked Go's ZIP against the download feed. go mod init axiom.local/vault, go get filippo.io/age@v1.4.0, go doc filippo.io/age, go list -m -u all, go get golang.org/x/sys@v0.51.0 golang.org/x/crypto@v0.62.0 and go mod verify succeeded. Verified hybrid API and current version from the release page, module proxy and downloaded package source. Selected native Windows Forms with a fixed local helper. go install filippo.io/age/cmd/age@v1.4.0 succeeded. Started provisioning govulncheck and a local race compiler. Advisory lookup on the package site unavailable, checking upstream and the Go vulnerability database separately. Next, implement four operations.

## 3 • Four CLI operations and first recovery
go mod tidy, gofmt -w cmd internal and go build -trimpath -o bin\axiom.exe ./cmd/axiom. The first build revealed a nil argument for the uintptr extended-attributes buffer in NtCreateFile. Corrected to zero, rebuilt successfully and ran the README PowerShell block using project-local TEMP. Separate init, fingerprint, seal and open processes succeeded. Get-FileHash comparison and the protected ACL check returned True. govulncheck ./... reported no vulnerabilities after rebuild. The upstream GHSA-32gq-x56h-299c advisory concerns plugins before 1.2.1. Native hybrid parsers only. Next, challenge staging and publication.

## 4 • Failure-safe publication
Added an early collision probe while retaining atomic no-replace rename. go test -count=1 -v ./internal/... initially caught an unused test import and an accepted CON.txt. Added explicit reserved-name validation and kept the regression. Rerun passed, including late collision, pinned directory, protected staging, closed writer, error injection and failure cleanup. Rebuilt and repeated the PowerShell walkthrough. New-Item -ItemType Junction plus CLI fingerprint and seal both refused the reparse path. Synthetic data only. Next, complete process, interoperability and observer evidence before the UI.

## 5 • Recovery evidence before desktop development
gofmt -w integration and go test -count=1 -v ./... with AXIOM_CLI pointing to the freshly built CLI passed on Windows. No skipped tests. TestRecoveryLab used separate processes and a separately built upstream age v1.4.0 in both directions. Negative tests, real ciphertext randomness, concurrent publication and deliberate valid substitution met expectations. TEST-REPORT.md records scope and limitations. Next, add the native interface.

## 6 • Native desktop
.\build.ps1 and go test ./cmd/axiom passed. The first .\test-desktop.ps1 caught Windows returning E_FAIL while clearing per-dialog state. Now request no Recent Documents entry, isolate dialogs by GUID and handle this specific cleanup failure. The test harness initially targeted only the Save edit control. Added Open's distinct ID. Rebuilt and reran the full desktop test successfully. Inspected wide, narrow and practice renders. Start-Process -WindowStyle Hidden, window title check and orderly close confirmed the actual standalone app initialized and exited 0. Next, separate research from production.

## 7 • Research separated
Reviewed OpenSSH signature documentation and NIST references. Wrote DESIGN-2047.md after base and desktop tests passed. go run ./research and go test -count=1 -v ./research exercised all 16 policy combinations, exactly four allowed, plus the fixed fictional lesson rule. No cryptographic thresholds, signing, ZK proof or migration claim. Next, final static, race, dependency and packaging review.
