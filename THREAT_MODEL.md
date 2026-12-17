# AXIOM Vault • Trust boundaries
**An attacker on either working device can read plaintext, steal the private key or change the recipient. A lost last key can mean permanent loss.** Keep originals. Experimental, for fictional data only.

## What travels where
```text
TRUSTED RECOVERY DEVICE                         TRUSTED ENCRYPTION DEVICE
init -> memory holds private + public
  |-> restricted private file (unencrypted)
  |   and any offline backup stay here
  +-> public recipient file ---- copy ---------> public recipient file
  +-> full public fingerprint == independent ==> compare before encrypting
                                                   |
                                             original plaintext file
                                                   |
                                             memory + age.Encrypt
                                                   |
                                             restricted temp (ciphertext)
                                                   |
copied archive <------ untrusted storage <--- new age archive
  |                      observer can copy
  |                      archive, public key, both apps and source
  + private file -> memory + age.Decrypt
                    |
                    v
          restricted temp (partial plaintext)
                    | authenticated EOF, flush, no replacement
                    v
          new plaintext file, never auto-opened
```
Temporary outputs live beside the chosen destination. Key creation may also stage private bytes in a restricted sibling until publication. The original plaintext and key remain. Any practice run on one device collapses these boundaries. Public fingerprints and local path selections can be visible on screen. No key or document bytes belong in the UI, telemetry, settings, binaries, logs or archive key slots.

## What can fail

| Event | Consequence and control |
|---|---|
| A stranger patches every screen or calls the core directly | Treat all code, build steps and distributions as public. The public recipient enables encryption. Recovery still requires the separate private identity under the library's assumptions. No bundled secret, UI lock, obfuscation, hidden override or destructive response. |
| Recipient substitution | Compare the entire fingerprint with the owner over a trusted independent channel. A matching note on the same download site proves nothing. Bind encryption to that digest. A compromised encryptor can lie. |
| Replacement or replay | Anyone with the public recipient can encrypt different bytes. Even a fully authenticated stream proves neither sender nor freshness. Require separate origin verification and a trusted current-version record for those properties. |
| Compromised machine, backup, build or OS | Processes running as the user and privileged operators may access keys, selected paths, temporary files and plaintext. ACLs cannot protect against them. Use trusted, patched machines and verified binaries. |
| Key loss or theft | No reset. Each backup can decrypt. A drive is offline only when disconnected. Keep private material out of sync folders, source and installer. Test recovery separately before relying on a backup. |

## Residual exposure
Assume honest local filesystem semantics and private user-controlled directories. Refuse unsupported storage and links. An attacker can deny service or replace files before selection or after publication. File names, sizes, approximate plaintext lengths, existence, timing, timestamps, directory entries and access patterns can be observable. CLI paths can appear in history or process lists. File dialogs and the OS may keep their own records. Crashes may leave partial files. Treat leftovers as sensitive. RAM, swap, dumps, snapshots, indexing, backups, journals and SSD wear leveling can retain copies. There is no secure-erasure promise. No forecast about 2047, unlimited computation, future cryptanalysis or endpoint integrity.

[OWASP resilience guidance](https://mas.owasp.org/MASVS/11-MASVS-RESILIENCE/) informs the assumption that local checks can be bypassed. This is a desktop design, with no MASVS certification claim.
