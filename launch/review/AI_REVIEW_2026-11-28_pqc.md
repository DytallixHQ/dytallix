# AI review, not an independent review: post-quantum cryptography and the G35 boundary (28 November 2026)

> **This review was written by an AI model.** It is one of the layers of
> agentic assessment that the [no independent review](../approvals/P01_E06_NO_INDEPENDENT_REVIEW_2026-11-13.json)
> decision describes. It is not an audit, not an independent review and not a
> human review, and nothing here may be cited as one.

| | |
|---|---|
| Reviewer | Claude (Anthropic), AI model |
| Model family | **Same model family that wrote much of this code** — a correlated, not independent, opinion |
| Code read | `5534eb4` on branch `claude/mainnet-phase1-957942` |
| Candidate | None: not frozen |
| Method | Reading the specifications, then the code, looking for ways to break it; running `e01_inventory.py --check`, `check_consensus_go_graph.py`, `check_consensus_cargo_profile.py` (host target), `check_no_classical.py` and its tests, the `dytallix-client-channel` and `dytallix-runtime-crypto` tests, and the Go `pqcp2p` and `crypto/mldsa65` tests (all pass; the Go test run fetched two test-only modules, `go-spew` and `yaml.v3`, from the module proxy); two throwaway programs outside the repository, run offline, that load a damaged ML-DSA-65 key through CIRCL and through the fork's `privval` |

## Scope

The cryptography in the production trust boundary and the G35 rule that no
classical public-key cryptography sits inside it:

- ML-DSA-65 verification in `node/crates/runtime-crypto` (generic verifier,
  ordinary v2 and v3, recovery, recovery sponsor) and the validator
  key-possession proof in `runtime/validator_lifecycle.rs`;
- the signing domains in `node/crates/protocol-types`;
- the engine fork's ML-DSA-65 key type, codec, batch verifier, commit
  verification and file signer (`upstream/crypto/mldsa65`, `crypto/encoding`,
  `crypto/batch`, `types/validation.go`, `privval/file.go`);
- the peer transport, wire version 2 (`internal/pqcp2p`), and its engine adapter
  (`internal/enginepqc/engine.go`, `seed_key.go`);
- the client channel (`node/crates/client-channel`, its server in
  `pqc-http-adapter/src/channel.rs`, the SDK's vendored copy and transport);
- root authorization's SLH-DSA-SHAKE-256s signing bytes and contexts;
- the G35 checks: `e01_inventory.py`, `check_consensus_go_graph.py`,
  `check_consensus_cargo_profile.py`, `sdk/scripts/check_no_classical.py` and the
  lockfiles in the repository.

Checked for each: FIPS 203/204/205 parameter sets, key and signature length and
encoding checks, domain separation and FIPS context strings, whether any path
accepts a signature it did not verify, randomness sources, constant-time
comparisons, handshake transcript binding, replay, and classical code reachable
from release builds.

**Not covered:** side-channel resistance of the libraries (`fips203`, `fips204`,
`aes-gcm`, CIRCL, Go's standard library), beyond noting where they fall back to
table-based code; the compiled release binaries and loaded providers (T01); the
Linux target of the Cargo profile check, which needs packages this machine had
not downloaded and was not run offline; the SDK and CLI beyond their client
channel and their feature defaults; custody and the root kits beyond their
signing bytes; economics, governance execution and genesis.

## Findings

Each finding is fixed, answered or open, on the record.

| # | Severity | Finding | State |
|---|---|---|---|
| 1 | Low (Risk) | **The engine loads a validator key whose `tr` field is damaged; only the supervisor's file hash stops it.** An ML-DSA-65 packed private key carries `tr`, a hash of its public key, at bytes 64 to 127. `NewPrivKeyFromBytes` only parses it (`upstream/crypto/mldsa65/key.go:77-86`). `privval` and the engine then compare the derived public key with the stored one (`upstream/privval/file.go:197`, `internal/enginepqc/engine.go:519`), but the derived key shares the private key's cached `tr`, so a flipped `tr` byte passes. Shown on the fork's code: with byte 64 flipped, `LoadFilePVCheckedBytes` returns no error; a signature verifies under `PrivKey.PubKey()` and fails under the stored and genesis key, so every vote would be rejected. The supervisor prevents this in operation: `priv_validator_key.json` is a pinned input whose whole-file SHA-256 is checked at every start (`native-supervisor/src/config.rs:1144-1167`, `:776-790`, called from `:971`), and a key damaged before registration fails the proof tool's check under the stored public key (`cmd/dytallix-validator-key/main.go:220-222`). The gap is in the engine's own guard: the peer key has one (`internal/pqcp2p/identity.go:47-58`, or a seed), the validator key, kept only in packed form (`main.go:79`), has none. Liveness only, no forgery. Reproduction and a proposed test are below. | Open: check the key in `NewPrivKeyFromBytes` as `ImportIdentity` does, or keep the validator key as a seed |
| 2 | Low (Risk) | **Two contract example lockfiles carry classical crates, and the G35 lockfile check does not read them.** `contracts/examples/algorithm_guard/Cargo.lock` and `contracts/examples/reward_splitter/Cargo.lock` hold `k256`, `ecdsa`, `elliptic-curve`, `curve25519-dalek` and `ed25519-zebra` (through `cosmwasm-crypto`); `check_no_classical.py` fails on both. CI checks six lockfiles (`.github/workflows/mainnet.yml:298-300`), not these. They are stale: `contracts/Cargo.lock` is clean, and no contract runs in the node (`wasmtime` is barred, `node/scripts/check_consensus_cargo_profile.py:16`). But `launch/PQC_ARCHITECTURE.md` says CI refuses a classical crate "in any mainnet Rust lockfile", and a reviewer who runs the check across the repository will see it fail. | Open: regenerate or delete them, or scan every tracked lockfile and list the exclusions |
| 3 | Info | **The validator key signs deterministically, with an empty FIPS 204 context, for both consensus and its possession proof** (`upstream/crypto/mldsa65/key.go:126`, `:190`; `runtime/validator_lifecycle.rs:321`; `runtime-crypto/src/pqc_verify.rs:163`). The two do not collide: vote and proposal sign bytes are length-delimited protobuf (`upstream/types/vote.go:154`, `:169`; `proposal.go:128`), so they start with a length varint and then field tags, never with `dytallix-validator-key-proof-v1\0`. FIPS 204 recommends hedged signing against fault attacks. Changing either breaks consensus, so it belongs in a later version. | Open |
| 4 | Info | **Every account path uses the empty FIPS 204 context and relies on its message prefix alone** (`runtime-crypto/src/ordinary.rs:107`, `ordinary_v3.rs`, `recovery.rs:115`, `recovery_sponsor.rs:79`). The prefixes are distinct and NUL-terminated. Ordinary v2 and v3 share `DYTALLIX/ACCOUNT-TRANSACTION\0` and are told apart only by the two-byte version after it (`protocol-types/src/ordinary.rs:10`, `:527-528`; `ordinary_v3.rs:13`, `:653-654`). That holds today; a third version must keep the version directly after the prefix. | Open |
| 5 | Info | **Go's AES without hardware support uses lookup tables**, which are not constant-time (Go's `crypto/internal/fips140/aes/aes_generic.go`). The peer transport's records use it only on a CPU without AES-NI and PCLMULQDQ. The Rust client channel's software fallback is constant-time. The host qualification (T01) should record the CPU flags. | Open |
| 6 | Info | **`pqc_signer` is compiled with the node package** because `dytallix-fast-launch/node/Cargo.toml` names its binaries but does not set `autobins = false`; `cargo metadata` lists it. It takes the secret key as a command-line argument (`src/bin/pqc_signer.rs:12`, `:32`), which shows in the process table and shell history. It is not in the release's binary list (`release/README.md:14`), and the inventory calls it tooling. | Open: set `autobins = false`, or move the tool |
| 7 | Info | **Pre-standard algorithms remain in the repository outside the node.** The SDK's default `compatibility` feature turns on round-3 SPHINCS+ (`sdk/crates/dytallix-core/Cargo.toml:10-11`, `src/keypair.rs:69`, `:162`). The `pqc/` crate uses round-3 Dilithium, Kyber and Falcon (`pqc/src/lib.rs:11-15`) though its manifest says ML-DSA and ML-KEM. Neither reaches the node (`check_consensus_cargo_profile.py:16-17` bars `dytallix-pqc` and `pqcrypto-*`), and the node accepts ML-DSA-65 only. | Open: for the SDK and CLI layer |
| 8 | Info | **Some transport records still describe an experimental, unreviewed engine.** `internal/pqcp2p/establishment.go:1-2` and `:25` say "local experimental" and "independent protocol review ... incomplete"; `node/consensus/cometbft/PQC_ENGINE_INTEGRATION.md` says the engine "still contains legacy cryptographic code" and "requires independent review". The classical code was deleted (E04 gap 20), and P01 decided on 13 November that no independent review will happen. `--production` still fails closed (`cmd/dytallix-pqc-engine/main.go:133-134`), as the inventory records. | Open |
| 9 | Info | **The peer transport's responder signs before it knows the initiator holds its key.** Any hello naming a pinned initiator's public key gets a signed offer (`internal/pqcp2p/establishment.go:121-135`). The offer covers a fresh ML-KEM key and a separate FIPS 204 context, so it is not useful as a signature. The cost is bounded: source IPs must match a pin, eight handshakes at once, at most 10 seconds each (`internal/enginepqc/engine.go:47`, `:264`, `:551-591`). | Open: by design, recorded here |

## Checked and found as recorded

- **Only ML-DSA-65 is accepted.** The generic verifier parses only `mldsa65`
  (`runtime-crypto/src/pqc_verify.rs:30-38`); each account verifier matches on
  `"mldsa65"` and refuses anything else; the engine's codec and key types accept
  only `ml_dsa_65` (`upstream/crypto/encoding/codec_pqc.go`,
  `upstream/internal/keytypes/keytypes_pqc.go`). The FIPS 204 sizes 1,952, 3,309
  and 4,032 are pinned by a test (`pqc_verify.rs:63-70`).
- **Lengths and encodings are checked before every verify.** Exact-length array
  conversion and `try_from_bytes` on every Rust path; `len(sig) != SignatureSize`
  and a size-checked key in the engine (`key.go:168-176`, `:186-190`); exact
  handshake sizes in both transports (`connection.go:220-233`,
  `client-channel/src/handshake.rs:55-73`). Key proofs and the consensus key are
  also checked as canonical base64 (`validator_lifecycle.rs:293-301`, `:362-364`).
- **No path accepts an unverified signature.** The fork has no batch verifier for
  ML-DSA (`upstream/crypto/batch/batch_pqc.go:6-7`); the verified-signature cache
  hits only when the signature, validator address and sign bytes all match
  (`types/validation.go:328-329`, `:475-476`); block validation verifies the last
  commit (`state/validation.go:102`). The node re-verifies ordinary and recovery
  envelopes when it settles them (`consensus_settlement.rs:8409`, `:8445`). No
  skip-verify switch was found in the node.
- **FIPS 203 input checks.** The client channel checks the encapsulation key's
  coefficients (`handshake.rs:349-353`); the peer transport uses Go's
  `mlkem.NewEncapsulationKey768`, which does the same (`establishment.go:151`).
  Key confirmations are compared in constant time (`hmac.Equal`,
  `establishment.go:205`, `:221`; `ct_eq`, `handshake.rs:287-292`, `:379`).
- **Handshake transcripts.** Wire version 2 signs the suite, network, the
  initiator's nonce, both full identity keys and the responder's fresh ML-KEM key,
  then the offer's signature and the ciphertext, each under its own role context
  (`establishment.go:244-261`). Keys come from HKDF-SHA-256 over the whole
  transcript, one per direction, and are released only after key confirmation.
  The client channel binds the suite, network, nonce, the pinned endpoint key, the
  client's encapsulation key and the ciphertext (`handshake.rs:115-130`), and the
  signature salts the key schedule (`:141-150`). Both sides contribute fresh key
  material, so a recorded handshake or record cannot be replayed into a new
  session.
- **Records.** AES-256-GCM with a 96-bit counter nonce, a separate key for each
  direction, the header as associated data, exact sequence checks and a cap of
  2^20 records per direction (`connection.go:306-408`, `client-channel/src/record.rs`).
  A message's end flag is authenticated, so a message cannot be cut short.
- **Pins.** Engine peers are pinned by the full 1,952-byte key, the derived ID and
  the exact address, inbound and outbound (`engine.go:549-611`); the peer key
  comes from a seed checked against the full pin (`seed_key.go:21-48`). The client
  channel pins the full endpoint key (`pin.rs:60-90`), and the SDK refuses plain
  HTTP except to a literal loopback address (`sdk/crates/dytallix-sdk/src/transport.rs:36-56`).
- **Randomness.** Rust uses `OsRng` and returns an error when it fails
  (`handshake.rs:212-218`); Go uses `crypto/rand`, and the fork's `CReader` is
  `crypto/rand.Reader` (`upstream/crypto/random.go:33-35`).
- **Root authorization.** SLH-DSA-SHAKE-256s with a context per action
  (`DYTALLIX/ROOT/v1/<action>`), length-prefixed signing bytes that bind the
  chain, action, sequence, window and artifact digest
  (`root-authorization/authorization.go:89-106`), and separate contexts for key
  validation and possession (`key_validation.go:49`, `possession.go:20`).
- **The G35 checks pass on this commit.** `e01_inventory.py --check` (exit 0);
  `check_consensus_go_graph.py` (PASS: eight graphs, no classical or TLS package;
  the only standard-library crypto is AES, GCM, HMAC, HKDF, ML-KEM, SHA-2, SHA-3
  and the disabled `boring` stubs that T01 still has to classify);
  `check_consensus_cargo_profile.py` on the host target (PASS, 109 packages);
  `check_no_classical.py` over the six lockfiles CI names (clean) and its tests
  (5 pass). The SDK's vendored client channel matches the node's byte for byte,
  apart from a licence file.
- **Two implementations agree.** `internal/clientchannel/vector_test.go`
  reproduces the Rust client channel's fixed-seed vector with CIRCL's ML-KEM-768
  and ML-DSA-65, so `fips204` and CIRCL agree on ML-DSA-65 with a context. No
  NIST known-answer vectors were found in the repository; `PQC_ARCHITECTURE.md`
  already lists them as a closure condition.

## Reproduction for finding 1

In a module outside the repository that replaces `github.com/cometbft/cometbft`
with `node/consensus/cometbft/upstream` (its `go.sum` copied;
`GOPROXY=off GOFLAGS=-mod=mod GOSUMDB=off go run .`):

```go
key, _ := mldsa65.GenPrivKey()
pv := privval.NewFilePV(key, "k.json", "s.json")
keyJSON, _ := cmtjson.Marshal(pv.Key)
stateJSON, _ := cmtjson.Marshal(pv.LastSignState)
var m map[string]any
_ = json.Unmarshal(keyJSON, &m)
packed := key.Bytes()
packed[64] ^= 1 // first byte of tr
m["priv_key"].(map[string]any)["value"] = packed // encoded as base64
bad, _ := json.Marshal(m)
loaded, err := privval.LoadFilePVCheckedBytes(bad, stateJSON, "k", "s")
sig, _ := loaded.Key.PrivKey.Sign([]byte("vote"))
fresh, _ := mldsa65.NewPubKeyFromBytes(key.PubKey().Bytes())
// At 5534eb4: err == nil;
// loaded.Key.PrivKey.PubKey().VerifySignature([]byte("vote"), sig) == true;
// loaded.Key.PubKey.VerifySignature([]byte("vote"), sig) == false;
// fresh.VerifySignature([]byte("vote"), sig) == false.
```

Proposed test: `TestNewPrivKeyFromBytesRejectsInconsistentTr` in
`upstream/crypto/mldsa65`, and `TestLoadFilePVCheckedBytesRejectsInconsistentTr`
in `upstream/privval`; each flips byte 64 of a packed key and expects an error.
Both would fail today.

## For the next layers

Findings 1 and 2; the Linux target of the Cargo profile check;
the compiled binaries (T01); the SDK and CLI; then this file again against the
frozen candidate.
