# Research notes • independent of the shipped vault
**No prediction of security in 2047.** No sender verification, freshness check, custodian scheme, credential proof or automated migration is in either application. Run `go run ./research` for the two offline policy examples and `go test ./research` for their checks. Neither production binary imports this program.

## Origin and freshness • evaluation only
A candidate for a separate workflow is maintained [OpenSSH](https://www.openssh.com/releasenotes.html), specifically [ssh-keygen detached signatures](https://man.openbsd.org/ssh-keygen). Its sign and verify modes support a designated signer identity, namespace and local allowed-signers file. This works offline. It also puts key provisioning, revocation, tool-version support and long-term signature algorithm review on the operator. Evaluate support on the intended Windows installation before adoption.

Sign an unambiguous versioned manifest binding an opaque archive ID, monotonically increasing revision, exact ciphertext digest and intended recipient fingerprint. Use a unique namespace and a dedicated signing key separate from the age key. Verify against an independently provisioned, protected allowed-signers list, the expected identity and exact namespace. Require full verification and digest matching on the same bytes used for recovery. A syntax check or an untrusted key sent alongside the archive is insufficient. A visible manifest may leak correlations.

A signed old revision remains valid. Keep the latest accepted revision and digest per archive in a protected external record, outside the replaceable archive store. Require a match with the independently authenticated current record, rejecting older revisions and same-version digest changes. If that record is unavailable, freshness is unknown. Plan signer changes and revocation. No signing was performed here.

## Distributed recovery • policy simulation
O is a mandatory offline custodian. A, B and C are independent custodians. 1 means available. Require O AND at least two of A, B and C.

| O | A | B | C | Policy |
|---|---|---|---|---|
| 0 | 0 | 0 | 0 | Deny |
| 0 | 0 | 0 | 1 | Deny |
| 0 | 0 | 1 | 0 | Deny |
| 0 | 0 | 1 | 1 | Deny |
| 0 | 1 | 0 | 0 | Deny |
| 0 | 1 | 0 | 1 | Deny |
| 0 | 1 | 1 | 0 | Deny |
| 0 | 1 | 1 | 1 | Deny |
| 1 | 0 | 0 | 0 | Deny |
| 1 | 0 | 0 | 1 | Deny |
| 1 | 0 | 1 | 0 | Deny |
| 1 | 0 | 1 | 1 | Allow |
| 1 | 1 | 0 | 0 | Deny |
| 1 | 1 | 0 | 1 | Allow |
| 1 | 1 | 1 | 0 | Allow |
| 1 | 1 | 1 | 1 | Allow |

Exactly four of sixteen combinations allow recovery. TestAllCombinations checks each row against an explicit list of masks, then counts. No keys are split or combined. Ordinary age recipients work as OR. A UI counter cannot enforce a threshold. Loss of O defeats availability even when A, B and C cooperate. Real integration would require a reviewed protocol with this exact access structure, secure setup, independent custody, rotation and recovery procedures, tests for collusion and failure, and independent expert review. See [NIST multi-party threshold cryptography](https://csrc.nist.gov/projects/threshold-cryptography).

## Limited disclosure • local decision only
Three invented learners have private lesson counts. The only question is whether at least five lessons were completed. The program prints each fictional alias and one Boolean. TestFixedEligibility checks the boundary. The program can see the count, and a reader of the fixture source can too. Repeated questions at adaptively chosen thresholds could narrow a count to its exact value. Even a single answer can reveal facts when combined with other data. There is no issuer binding, verifier, proof, anti-replay mechanism or zero-knowledge guarantee. A genuine proof would need a specified statement, trusted issuer and credential validation, reviewed proof system and a working independent verifier. See [NIST privacy-enhancing cryptography](https://csrc.nist.gov/projects/pec).

## Migration • proposed procedure
1. Inventory format, recipient fingerprints, trusted origin records, tooling versions and tested recovery environments. Keep a known-good offline reader. The tested pair here uses binary age and age CLI v1.4.0, with native hybrid keys only. Verify later versions on copies first.
2. On a trusted machine verify any external origin and latest-version record. Recover the complete stream to restricted new storage. Require authenticated EOF. Stop on any failure.
3. Provision and back up a fresh identity under the then-reviewed target scheme. Verify its fingerprint independently. Re-encrypt to a new archive, keeping the old archive, recovery material and original intact. Record the migration separately.
4. Recover again on another trusted machine from the intended backup. Compare exact bytes with the authenticated recovery. Verify new origin and version records, and test compatibility before considering retirement under a documented retention policy.
5. Migration cannot recall older stolen ciphertext, compromised keys or historical plaintext. Retain awareness of all historical exposures. Review formats and support periodically following [NIST crypto agility](https://csrc.nist.gov/projects/crypto-agility).
