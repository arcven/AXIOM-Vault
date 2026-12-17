# Verification evidence
Windows 11 build 26300 • x64 • local NTFS • PowerShell 7.7. All cases use generated fixtures. The two devices and observer are folders under one account. Each CLI invocation exits before the next. The observer experiment tests the program's handling of missing secrets, without OS isolation or any claim to prove the hardness of the cryptography.

| Test | Expected | Observed |
|---|---|---|
| TestRecoveryLab | Two independent identities. Only public file transferred to sender. Fresh process recovery identical | Distinct fingerprints. Exact bytes matched, original unchanged. SHA-256 encoding matched independent calculation |
| TestRecoveryLab/Observer | Public recipient, archive, copied CLI and Go/C# source insufficient | Missing, public-only and unrelated keys rejected by copied CLI and core. Same after bypassing a test-only screen lock. No output |
| TestRecoveryLab/UpstreamAge | Compatible upstream CLI in both directions | age v1.4.0 decrypted AXIOM. AXIOM decrypted age -R output. Both exact. Separate upstream executable shares the Go library, so this is interoperability evidence only |
| TestCorruption | No publication on damaged stream | Byte flip near end, truncation, appended bytes, malformed and oversized headers all rejected. No leftover temp, input unchanged |
| TestSizesAndUnicode | Exact recovery at boundaries and Unicode names | Passed 0, 1, 65,535, 65,536, 65,537, 131,072 and 33,554,437 bytes. Fixture comparisons allocate full buffers in test code |
| TestRecipientAndAlias | Refuse changed digest, unrelated key type, duplicate, malformed, oversized and private recipients, private data prefix, aliases and collisions | All refused, original bytes retained. Preexisting public destination prevented private creation |
| TestStaging, TestLateCollision, TestFailedFlush | Restricted staging, pinned directory, cleanup on abort, no replace or publish after writer failure | Passed. Created a competing file after staging, its content survived. Early writer close caused safe failure |
| TestRejectTargets and PowerShell junction check | Reject unsafe paths, links and inherited key ACL | Passed including hard link, CON.txt regression, stream, traversal, case alias, UNC, controls, junction input and output |
| TestWriteFailures | Fail during partial copy, disk-full write or final chunk | Injected unexpected EOF after 91 bytes, Windows disk-full error after 72,000 bytes, and failed age finalization. No output. No live disk was filled |
| TestConcurrentPublication | Only one writer wins | 1 of 12 succeeded. Output identical, no stage leaked |
| TestRandomnessAndReplacement | Different ciphertexts, same recovered bytes, substitution possible | Both recovered exactly. Complete replacement decrypted to the replacement bytes. No origin or rollback protection |
| TestRecoveryLab/Redaction | No generated plaintext or key markers in captured artifacts | Searched for a random 40-byte marker and both complete private key lines in the CLI executable, archive, public file, captured success and error streams, and any top-level .log/.json/.config files in the three fixture folders. No match. No application settings or log files created |

The disk-full and interrupt cases inject I/O errors in tests. No replacement cipher or simulated successful decryption exists. No physical power failure, kernel fault, live malicious endpoint, memory-forensic analysis or SSD erasure test was conducted. The 32 MiB case exercises streaming without imposing a memory ceiling on the test process.
