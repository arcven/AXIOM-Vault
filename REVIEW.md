# Engineering review • 17 December 2026
This is a separate self-review by the implementer. No independent audit or certification has taken place. The review assumes a trusted user account and OS. Use fictional data.

## Highest residual risk
A process with the same user's authority on the recovery machine can read the **unencrypted identity** or observe plaintext. The offline copy also grants full decryption. A compromised sender can replace the recipient or read the original. No choice of UI lock addresses this.

A reviewer can reproduce the boundary in an isolated Windows lab with synthetic fixtures. Inspect the owner, protected flag and explicit rule with Get-Acl without printing the key. Confirm an unrelated standard account lacks read access. Under the owner's account, run TestRecoveryLab/UpstreamAge and confirm an independent compatible client can decrypt with the same identity without opening AXIOM. Under TestRecoveryLab/Observer confirm removing the UI gate provides no decryption without the identity. Test a physical backup restore on a separate trusted machine before relying on custody procedures. The two-account and physical tests still need separate environments.

## Findings and decisions

| Area | Evidence and corrective action | Remaining exposure |
|---|---|---|
| Key handling | Only age.GenerateHybridIdentity, ParseHybridRecipient and ParseHybridIdentity enter the file workflow. The CLI accepts paths. Canonical round-trip, 8 KiB cap and independent digest match before sealing. One recipient passed to age.Encrypt. Explicit owner SID and protected single full-access ACE verified by handle on creation and private use. | No in-memory zeroization guarantee. A user can confirm a bogus fingerprint. The key prefix guard does not classify arbitrary secret data. No protection against endpoint or backup compromise. |
| Dependencies | Inspected module source, go.mod, go.sum and go version -m. Checked the upstream advisory, Go source and binary scans. go mod why net traced the package to x/sys/windows. No application networking, HTTP server, plugin dispatch or updater. Reviewed the C# bridge for a fixed sibling path, no shell and one redirected request. | Static inspection is not a packet capture. Native dialogs and OS services may perform their own operations. The two unsigned executables must be distributed together through a trusted channel. |
| Publication | Checked component-relative NtCreateFile, directory handles, no reparse traversal, one link, NTFS and owner checks. File creation is exclusive and restrictive from the first write. An early name check is advisory. Handle-relative FileRenameInformation with ReplaceIfExists zero decides the race. Cleanup uses FileDispositionInformation on the held handle. | Only the immediate parent and input ownership are checked. A user-owned directory may grant others write access. Use private, non-shared, unsynced folders. Files can change before opening or after publication. The two key outputs are separate commits. |
| Failure paths | Reviewed stream and file closes, sync, bounded reads, writer errors, fixed external errors and late collisions. Added a guarded stream call so an unexpected panic takes the normal close/abort path. Added emergency key-stage cleanup. Re-ran tests with injected partial plaintext failure and panic. | A hard crash can strand restricted data. A final handle or console error can occur after successful publication. Check the destination before retrying. |
| Desktop | Native COM dialogs use isolated IDs and request exclusion from recent items. Form selections clear when switching and private path fields clear after submission. Both success and error flows were tested on the compiled form. | Windows sometimes rejected dialog state cleanup. The app cannot guarantee no OS traces. File names can appear on screen, in command histories, or in OS records. |

## Read the evidence
[Threat model](THREAT_MODEL.md) · [Test report](TEST-REPORT.md) · [Dependency inventory](DEPENDENCIES.md) · [Research design](DESIGN-2047.md)

No part of the local history or handover constitutes a claim that the algorithms will remain secure in a particular future year.
