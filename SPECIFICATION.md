# Dytallix Mainnet v1 Protocol & Economic Specification

| | |
|---|---|
| Network | `dytallix-mainnet-1` (network code 1) |
| Source commit | `8bbfd44` (`DytallixHQ/dytallix`, `main`, 28 November 2026) |
| Status | DRAFT. Mainnet is NO GO; no mainnet genesis has been built (§12) |
| Verification | 28 November 2026: every citation in §1–§10 was re-read against the source by two independent passes, and 26 corrections were applied. Items neither pass could confirm are listed in §12 |
| Supersedes | The v1.0 Foundational, Technical and Tokenomics whitepapers (January 2026), archived in `docs/archive/v1-jan-2026/` |

**Reading rules.**

- The source tree is normative. Where this document and the code disagree, the code is right and this document has a defect.
- Every parameter cites its definition. Paths are relative to the repository root.
- Values are of two kinds, and each is labeled:
  - **code constant**: fixed in source.
  - **approved launch value**: a genesis-profile input recorded in `launch/E05_VALUES.json`. These bind only once the genesis is built and signed.
- Items the source does not settle are listed in §12 and are not guessed at.

**Path abbreviations.**

| Abbrev. | Path |
|---|---|
| `NS/` | `node/dytallix-fast-launch/node/src/` |
| `PT/` | `node/crates/protocol-types/src/` |
| `RC/` | `node/crates/runtime-crypto/src/` |
| `CC/` | `node/crates/client-channel/src/` |
| `AE/` | `node/crates/adaptive-emission/src/` |
| `CB/` | `node/consensus/cometbft/` |
| `P2P/` | `node/consensus/cometbft/internal/pqcp2p/` |
| `ENG/` | `node/consensus/cometbft/internal/enginepqc/` |
| `RA/` | `node/consensus/root-authorization/` |
| `E05` | `launch/E05_VALUES.json` |
| `V1SPEC` | `launch/MAINNET_V1_SPEC.md` |
| `TRUST` | `launch/TRUST_MODEL.md` |

---

## 1. Abstract & Scope

### 1.1 What this document covers

Dytallix mainnet v1 is a proof-of-stake account chain whose every public-key operation is post-quantum. It consists of:

- a Rust consensus application executing a fixed set of native transactions;
- a fork of CometBFT v0.40.0 with all classical cryptography removed;
- a custom post-quantum peer transport and client channel;
- a 3-of-5 SLH-DSA root authority for genesis, upgrades and emergency controls.

Sections 2–9 are normative for `dytallix-mainnet-1`. Section 10 describes off-chain products and is informative. Appendix A describes work that is not part of v1.

### 1.2 Threat horizon

- **CRQC.** A cryptographically relevant quantum computer running Shor's algorithm breaks RSA, finite-field and elliptic-curve discrete-log schemes in polynomial time. Signatures become forgeable and key exchanges recoverable.
- **Harvest now, decrypt later (HNDL).** Traffic recorded today under a classical key exchange can be decrypted once a CRQC exists. Confidentiality must therefore be post-quantum before the CRQC arrives, not after.
- **Ledger exposure.** A chain that publishes classical public keys exposes every such account to retroactive key recovery. Migration after the fact requires every holder to act in time.

### 1.3 Zero-Legacy Mandate

No classical public-key cryptography exists in any release binary.

- The node's Rust lockfile contains no `ed25519`, `secp256k1`, `x25519`, `ring` or `rustls` entry (`node/Cargo.lock`); CI refuses such a crate (`launch/PQC_ARCHITECTURE.md`, G35).
- The engine fork's only key package is `mldsa65` (`CB/upstream/crypto/`). `Ed25519ValidatorUpdate` panics (`CB/upstream/abci/types/pubkey_pqc.go:19-20`).
- CometBFT's SecretConnection (X25519, Ed25519, ChaCha20-Poly1305) is stubbed out to an error (`CB/upstream/p2p/transport_pqc.go:10-13`).
- There is no hybrid mode and no classical fallback (`TRUST:25-27`).

Symmetric primitives and hash functions (AES-256-GCM, HKDF-SHA-256, SHA-2, SHA-3) are in use. They are not public-key cryptography; Grover's algorithm gives at most a quadratic speed-up against them.

Residue that carries no runtime path: classical type-name constants (`CB/upstream/types/params_keys_pqc.go:6-10`), a protobuf `oneof` (`CB/upstream/proto/tendermint/crypto/keys.pb.go:80-93`), and classical modules still listed in `CB/upstream/go.mod:13,31,44`.

---

## 2. System Architecture Overview

### 2.1 The v1 stack

| Layer | Component | Definition |
|---|---|---|
| Accounts | Account model v2: stable 32-byte account IDs, ML-DSA-65 keys, rotation and recovery | `PT/address.rs`, `PT/recovery.rs` |
| Peer transport | `pqcp2p` wire version 2: ML-KEM-768 + ML-DSA-65 mutual authentication, AES-256-GCM records | `P2P/establishment.go`, `P2P/connection.go` |
| Client channel | ML-KEM-768 + endpoint ML-DSA-65 signature, one request per connection | `CC/handshake.rs` |
| Consensus | CometBFT v0.40.0 fork, ML-DSA-65 votes and proposals | `CB/go.mod:7,12`, `CB/upstream/crypto/mldsa65/key.go` |
| ABCI boundary | Unix socket to a Go bridge, JSON lines to the Rust application | `ENG/engine.go:175`, `CB/cmd/dytallix-comet-bridge/main.go:31-32` |
| Execution | Native transaction state machine (`dytallix-fast-node`) | `NS/consensus_settlement.rs:565-594` |
| State | RocksDB; Jellyfish Merkle tree over SHA3-256 | `NS/state_tree.rs:4-8,33-39` |
| Root authority | SLH-DSA-SHAKE-256s, 3 of 5, verified by a pinned helper process | `RA/authorization.go`, `NS/emergency_verifier.rs` |

The ABCI bridge accepts lines up to 12 MiB and allows 120 s per call (`CB/cmd/dytallix-comet-bridge/main.go:31-32`). Vote extensions are stubbed (`CB/cmd/dytallix-comet-bridge/application.go:308-311`).

### 2.2 Non-goals of v1

- **No smart contract VM.** v1 executes native, deterministic protocol transactions only.
  - The node has no WASM dependency (`node/dytallix-fast-launch/node/Cargo.toml:8-36`).
  - `contracts/` is a separate workspace the node does not link (`node/Cargo.toml:2-11`, `contracts/Cargo.toml:14-19`).
  - No transaction variant deploys or executes code (§7.1).
  - Consequently there is no contract reentrancy surface, no VM escape surface and no precompile set at genesis.
- **No cross-chain bridge.** (`contracts/README.md`.)
- **No external oracle.** The emission controller's input is derived from committed blocks (`NS/consensus_settlement.rs:3335-3344`).
- **No gRPC, WebSocket or TLS listener.** The config check refuses a gRPC address and TLS files (`ENG/engine.go:163`); the absence of WebSocket is stated in `V1SPEC` (RPC row) and is not enforced by that check.
- **No downtime penalty and no jailing.** (§6.5.)
- **No peer discovery.** PEX and seed nodes are refused by the config check (`ENG/engine.go:163`).
- **No fee market.** Gas price is a governed constant; there are no tips (§8.3).
- **No treasury spending.** The treasury pool is credited and has no debit path (§8.5).

---

## 3. Cryptographic Specification

### 3.1 Primitive inventory

| Use | Algorithm | Standard | Implementation |
|---|---|---|---|
| Transactions, accounts | ML-DSA-65 | FIPS 204 (final) | `fips204` 0.4.6, optional dependency with features `default-rng` and `ml-dsa-65`, so no other ML-DSA parameter set is compiled (`node/crates/runtime-crypto/Cargo.toml:12`, `node/Cargo.lock:570`) |
| Validator votes, proposals | ML-DSA-65 | FIPS 204 (final) | `cloudflare/circl` v1.6.3 (`CB/go.mod:6`, `CB/upstream/crypto/mldsa65/key.go:126`) |
| Peer and endpoint identity | ML-DSA-65 | FIPS 204 (final) | circl (Go, `P2P/establishment.go:259`); `fips204` (Rust, `CC/handshake.rs:360`) |
| Peer transport key exchange | ML-KEM-768 | FIPS 203 (final) | Go standard library `crypto/mlkem` (`P2P/establishment.go:7-11,125`) |
| Client channel key exchange | ML-KEM-768 | FIPS 203 (final) | `fips203` =0.4.3, feature `ml-kem-768` (`node/crates/client-channel/Cargo.toml:11-15`) |
| Root authority | SLH-DSA-SHAKE-256s | FIPS 205 (final) | circl v1.6.3 (`RA/go.mod:5`, `RA/authorization.go:17-21`) |
| Record encryption | AES-256-GCM | SP 800-38D | `aes-gcm` 0.10.3; Go `crypto/aes` (`CC/record.rs`, `P2P/connection.go:324-332`) |
| Key derivation | HKDF-SHA-256 | RFC 5869 | `hkdf` 0.12.4; Go `crypto/hkdf` (`CC/handshake.rs:141-151`, `P2P/establishment.go:273-274`) |
| State tree, tx ID, account ID | SHA3-256 | FIPS 202 | `sha3` 0.10.8 (`NS/state_tree.rs:21`, `PT/address.rs:94`) |
| App hash, engine hashes, transcripts | SHA-256 | FIPS 180-4 | `sha2` 0.10.9; `CB/upstream/crypto/tmhash/hash.go:4-20` |
| Root artifact digest | SHA-512 | FIPS 180-4 | `RA/authorization.go:69` |
| Root kit seal key | SHAKE256 | FIPS 202 | `RA/seal.go:120`, `RA/kit.go:47-48` |

**No Round-3 primitive is reachable from the node.** The verifier enum has one variant, `MlDsa65` (`RC/pqc_verify.rs:16-19`), and network 1 rejects any other algorithm (`RC/ordinary.rs:88,109`). Residue with no verifier behind it: the wire tables still name `mldsa87` (`PT/ordinary.rs:28`) and a `LegacyDilithium5` code `0x8001` (`PT/address.rs:40,47`).

**BLAKE3 is not a consensus primitive in v1.** It is linked, but its only node uses are legacy address and hash helpers with no callers (`NS/addr.rs:20,44`, `NS/util/hash.rs:3`). The v1.0 papers' BLAKE3 addresses and hashes are superseded by SHA3-256.

### 3.2 Byte sizes

| Object | Bytes | Source |
|---|---|---|
| ML-DSA-65 public key | 1,952 | `RC/pqc_verify.rs:67-69` |
| ML-DSA-65 secret key | 4,032 | `RC/pqc_verify.rs:67-69` |
| ML-DSA-65 signature | 3,309 | `RC/pqc_verify.rs:67-69`; `PT/ordinary.rs:27` |
| ML-KEM-768 encapsulation key | 1,184 | FIPS 203; taken from `ml_kem_768::EK_LEN` (`CC/handshake.rs:37-38`) |
| ML-KEM-768 ciphertext | 1,088 | FIPS 203; `ml_kem_768::CT_LEN` (`CC/handshake.rs:37-38`) |
| ML-KEM-768 shared secret | 32 | FIPS 203 |
| SLH-DSA-SHAKE-256s public key | 64 | `RA/authorization.go:17-21` |
| SLH-DSA-SHAKE-256s secret key | 128 | `RA/authorization.go:17-21` |
| SLH-DSA-SHAKE-256s signature | 29,792 | `RA/authorization.go:17-21` |

### 3.3 ML-DSA-65 (FIPS 204)

**Ring.** R_q = Z_q[X]/(X^256 + 1) with q = 8,380,417 = 2^23 − 2^13 + 1.

- q ≡ 1 (mod 512), so Z_q contains a primitive 512th root of unity (ζ = 1753).
- X^256 + 1 therefore splits into 256 linear factors, and the NTT is a full 256-way transform. Multiplication in the NTT domain is coefficient-wise.

**Parameters.** (k, ℓ) = (6, 5); η = 4; τ = 49; β = τ·η = 196; γ1 = 2^19; γ2 = (q − 1)/32 = 261,888; ω = 55; d = 13; challenge hash c̃ of 48 bytes.

**Distributions.**

- Public matrix A ∈ R_q^{k×ℓ}: expanded from a seed with SHAKE128.
- Secret vectors s1 ∈ R^ℓ, s2 ∈ R^k: coefficients sampled **uniformly** from [−η, η].
- Mask y ∈ R^ℓ: coefficients uniform in (−γ1, γ1].
- Challenge c: exactly τ coefficients in {−1, +1}, the rest 0.

**Key.** t = A·s1 + s2, split as t = t1·2^d + t0. Public key is (ρ, t1); t0 stays in the secret key.

**Hardness.** Key recovery reduces to Module-LWE; strong unforgeability reduces to Module-SIS (and SelfTargetMSIS in the QROM).

**Signing (Fiat-Shamir with Aborts).** For each attempt:

1. w = A·y; w1 = HighBits(w, 2γ2).
2. c̃ = H(μ ‖ w1Encode(w1)); c = SampleInBall(c̃).
3. z = y + c·s1; r0 = LowBits(w − c·s2, 2γ2).
4. **Abort and retry** if ‖z‖∞ ≥ γ1 − β or ‖r0‖∞ ≥ γ2 − β.
5. Compute the hint h = MakeHint(−c·t0, w − c·s2 + c·t0, 2γ2).
6. **Abort and retry** if ‖c·t0‖∞ ≥ γ2 or the number of 1s in h exceeds ω.

Output σ = (c̃, z, h). The first abort makes z independent of s1. The second ensures HighBits(w − c·s2) = w1. The third and fourth keep the hint valid and encodable.

**Verification.** Accept iff all hold:

- ‖z‖∞ < γ1 − β;
- the hint h is well-formed with at most ω ones;
- c̃ = H(μ ‖ w1Encode(UseHint(h, A·z − c·t1·2^d, 2γ2))).

The verifier does not recover w. It recovers w1, the high bits, using the hint to correct for the missing c·t0 term. No statement about the low bits of A·z − c·t is part of verification.

**Deployment details.**

| Signer | Mode | FIPS 204 context | Source |
|---|---|---|---|
| Account transactions (verify) | n/a | empty | `RC/ordinary.rs:107` |
| Validator votes and proposals | deterministic | empty | `CB/upstream/crypto/mldsa65/key.go:126` |
| Peer transport | hedged (randomized) | `Suite/<role>` | `P2P/establishment.go:259,270` |
| Client channel endpoint | hedged | `Suite/endpoint-offer` | `CC/handshake.rs:132-134,360` |
| SDK wallet | deterministic, seed = BLAKE3(label ‖ sk ‖ msg) | empty | `sdk/crates/dytallix-core/src/keypair.rs:306-308,413-418` |

Where the FIPS context is empty, domain separation is carried in the signed message itself (§7.3).

**Verification performance claims.** ML-DSA has no algebraic batch verification across distinct keys or messages, and none is implemented: `CreateBatchVerifier` returns `nil, false` (`CB/upstream/crypto/batch/batch_pqc.go:6-7`). The Rust node path has no parallel or explicit SIMD signature verification. Each signature is verified individually; a block carries at most 200 signature checks (§6.3).

### 3.4 ML-KEM-768 (FIPS 203)

**Ring.** R_q = Z_q[X]/(X^256 + 1) with q = 3,329.

- q ≡ 1 (mod 256) but q ≢ 1 (mod 512), so Z_q has a primitive 256th root of unity (ζ = 17) and no 512th root.
- X^256 + 1 therefore splits into 128 irreducible **degree-2** factors. The NTT yields 128 degree-1 residues, and multiplication is 128 base-case products of linear polynomials.

**Parameters.** k = 3; η1 = η2 = 2; (d_u, d_v) = (10, 4). Decapsulation failure probability 2^−164.8 (FIPS 203).

**Distributions.** Secret and error coefficients are sampled from a **centered binomial distribution** CBD_η: the difference of two sums of η uniform bits, with support [−η, η].

**Hardness.** IND-CPA security of the underlying K-PKE reduces to Module-LWE. ML-KEM applies a Fujisaki-Okamoto transform with implicit rejection for IND-CCA2.

**Use.** Ephemeral only; no static KEM key exists. In the peer handshake the responder generates the key and the initiator encapsulates (§5.1). In the client channel the client generates the key and the endpoint encapsulates (§5.4).

### 3.5 SLH-DSA-SHAKE-256s (FIPS 205)

A stateless hash-based signature: a hypertree of XMSS trees over WOTS+, with FORS few-time signatures at the leaves. Security rests only on properties of SHAKE256.

**Parameters.** n = 32; h = 64; d = 8; h′ = 8; a = 14; k = 22; w = 16. NIST category 5.

**Use.** Root authority only. Signing is randomized (`RA/authorization.go:125`). The 29,792-byte signature and slow signing are acceptable because root controls are rare.

### 3.6 Security estimates

Estimates are Core-SVP costs for the best known lattice attack at BKZ block size β: classical sieving costs 2^{0.292β}, quantum sieving 2^{0.265β}. For a fixed β the quantum figure is always the lower one.

| Scheme | Problem | β | Classical, 2^{0.292β} | Quantum, 2^{0.265β} | NIST category |
|---|---|---|---|---|---|
| ML-KEM-768 | Module-LWE | 625 | 2^182 | 2^165 | 3 |
| ML-DSA-65 | Module-LWE (key recovery) | 624 | 2^182 | 2^165 | 3 |
| ML-DSA-65 | Module-SIS (forgery) | 638 | 2^186 | 2^169 | 3 |
| SLH-DSA-SHAKE-256s | hash preimage / collision | n/a | 2^256 / 2^128 | n/a | 5 |

- Block sizes are those reported in the CRYSTALS Round-3 submission documents for Kyber768 and Dilithium3; the standardized parameter sets are unchanged in these dimensions. **To verify against the cited submissions before publication.**
- Category 3 is defined as at least as hard to break as AES-192 key search.
- Core-SVP counts one SVP call and ignores memory and polynomial factors. It is a conservative lower bound, not a concrete attack cost.
- A category-3 KEM does not give category-3 security to a whole protocol. The transports' transcript hash, HKDF and key confirmation use SHA-256 (`P2P/establishment.go:273-287`), whose collision resistance is 128 bits classically.
- Algorithm conformance is not FIPS 140 module validation, and no result here establishes side-channel resistance (`launch/PQC_ARCHITECTURE.md`).

---

## 4. Identity, Addressing & Root Authority

### 4.1 Address derivation

The node has no type named `D-Addr`; that is the legacy papers' term for the account address specified here. (The SDK keeps a legacy `DAddr` type, §10.1.)

```
account_id = SHA3-256( "DYTALLIX/ACCOUNT-ORIGIN/V1\0"
                       ‖ network        (u8)
                       ‖ len(chain_id)  (u16 BE) ‖ chain_id
                       ‖ algorithm      (u16 BE)
                       ‖ len(pk)        (u32 BE) ‖ pk )

payload    = [ version = 1, kind = 1 ] ‖ account_id        (34 bytes)
address    = Bech32m( hrp, payload )
```

Source: `PT/address.rs:6-9,73-109`.

- HRP: `dytallix` on mainnet; `tdytallix` and `ddytallix` on test and development networks.
- Length on mainnet: 8 (HRP) + 1 (separator) + 55 (data) + 6 (checksum) = 70 characters (`PT/address.rs:113`).
- Canonical form is lowercase (`PT/address.rs:119,140`).
- The chain ID and network code are inside the hash, so the same key yields different addresses on different networks.

### 4.2 Key exposure

**There is no commit-reveal scheme.** The full ML-DSA-65 public key is carried in every signed transaction body (`RC/ordinary.rs:87-101`).

- An address that has only received funds has published a hash of its key, not the key.
- The first outgoing transaction publishes the key. This is acceptable because ML-DSA public keys are not known to be vulnerable to quantum attack; hiding the key is not a security requirement.

### 4.3 Account lifecycle and key rotation

- **Creation.** Any valid address can receive. The first transfer to an address creates the account and burns a creation fee (approved launch value 10 DRT, `E05:1061`; burn at `NS/ordinary_fee_settlement.rs:480-487`).
- **Stable identity.** `account_id` is derived once from the origin key and does not change on rotation (`PT/address.rs:71`).
- **Rotation.** `Rotate { active, replacement }` is a recovery action (`PT/recovery.rs:111-114`), metered at `NS/recovery_fees.rs:1172`. Each key carries a generation; a transaction must name the active key and generation (`NS/ordinary_authority.rs:426-446`).
- **Recovery.** Recovery action kinds are Enroll, Spend, Rotate, Start, Finalize, Cancel, Resume, StagePolicy, ActivatePolicy, CancelPolicy (`PT/recovery.rs:103-145`). The recovery profile activates at height 1 (derived, `E05:247`).
- **Validator keys.** `ValidatorRotateKey` replaces a consensus key with an ML-DSA-65 possession proof. A consensus key is never reused (`NS/runtime/validator_lifecycle.rs:1490-1491`).

### 4.4 Root authority

Five key kits are held by five people, one each. Kit N holds key N of each role. Any three kits act (`TRUST:16`).

**Roles and thresholds.**

| Role | Gates | Threshold | Source |
|---|---|---|---|
| Genesis | The root genesis a production node will start from | 3 of 5 | `NS/root_genesis/threshold.rs:17-19,75,121`; `RA/genesis_threshold.go:24-25` |
| Upgrade | State migrations, release handover, post-halt restart, kit replacement | 3 of 5 | `NS/upgrade/v2/upgrade.rs:25-26,101`; `NS/release_handover.rs:119,806` |
| Freeze | Freezing user transactions while consensus continues | 3 of 5 | `NS/emergency_freeze.rs:156-159,671-687` |
| Resume | Lifting a freeze | 3 of 5 | `NS/emergency_freeze.rs:156-159,671-687` |

The Go envelope defines three action strings; freeze and resume share the `emergency` action and are separated by key set and payload (`RA/authorization.go:27-31`). Control kinds are emergency, upgrade, handover, kit replacement and restart (`RA/control.go:80-90`).

**Signed message.** (`RA/authorization.go:96-106`)

```
"DYTALLIX-ROOT-AUTHORIZATION\0"
‖ version (u16 BE)
‖ len(profile) (u16 BE) ‖ profile
‖ len(chain)   (u16 BE) ‖ chain
‖ len(action)  (u16 BE) ‖ action
‖ sequence (u64 BE) ‖ not_before (u64 BE) ‖ not_after (u64 BE)
‖ SHA-512(artifact)
```

FIPS 205 context string: `DYTALLIX/ROOT/v1/<action>`.

**Checks.**

- Chain, action, exact sequence number, artifact digest and height window (`RA/authorization.go:157-166`).
- The window is at most 34,560 blocks and is anchored to a finalized app hash (`NS/upgrade/v2/upgrade.rs:631-656`; `E05:2031,2049`).
- Signatures must be strictly sorted, which rejects duplicates, and must belong to policy keys (`NS/upgrade/v2/upgrade.rs:657-674`).
- The genesis authorization uses sequence 1 and heights 0..0.

**Verification boundary.** The Rust node does not verify SLH-DSA in-process. It calls a helper process pinned by SHA-256 digest, which verifies one signature per call (`NS/emergency_verifier.rs:1,14,174`; `RA/verification_wire.go:51-65`). Threshold counting is done in Rust.

**Notice periods.** Each takes effect only after a notice of 120,960 blocks, seven days at the nominal 5-second block (§6.2), counted in blocks only.

- Upgrades: the upgrade policy's `min_notice_blocks` (`NS/upgrade/v2/upgrade.rs:709-715`; `E05:2013`).
- Handovers: the handover policy's `min_notice_blocks` (`NS/release_handover.rs:868`; `E05:2153`).
- Kit replacements: the handover policy's value; they have no parameter of their own (`NS/kit_replacement.rs:149`).

**Kit replacement.** Signed by three current upgrade keys together with possession proofs from the new keys (`NS/kit_replacement.rs:385-425`); effective after the notice period (`NS/kit_replacement.rs:448-451`). It covers the upgrade, freeze and resume roles (`RA/control.go:96`); genesis keys are single-use.

**What root authority does not control.** Account balances, including the founder's bucket accounts (`TRUST:17`). Operational keys never acquire root authority.

---

## 5. Networking & P2P Security

### 5.1 Peer handshake (`pqcp2p` wire version 2)

Suite: `dytallix-pqcp2p-component-v2/mlkem768/mldsa65/hkdfsha256/aes256gcm` (`P2P/establishment.go:21`). Frames are `DYPH | ver=2 | type | len16` (`P2P/connection.go:234-247`). Message order (`P2P/connection.go:136-218`):

| # | Direction | Message | Content |
|---|---|---|---|
| 1 | I → R | Hello | 1-byte network length, network (1 to 64 bytes), 32-byte nonce, both full ML-DSA-65 public keys, in clear (`P2P/connection.go:263-272`; `P2P/establishment.go:101`) |
| 2 | R → I | Offer | ephemeral ML-KEM-768 key `kemPK`; signature over `encode(Suite, network, nonce, I, R, kemPK)`, context `Suite/responder-offer` (`P2P/establishment.go:125-130,244-246`) |
| 3 | I → R | Response | ciphertext `ct` = Encaps(`kemPK`); signature over `encode(offerMsg, offerSig, ct)`, context `Suite/initiator-response` (`P2P/establishment.go:155-158,247-249`) |
| 4 | R → I | ServerFinished | HMAC-SHA-256 key confirmation (`P2P/establishment.go:285-290`) |
| 5 | I → R | ClientFinished | HMAC-SHA-256 key confirmation |

**Authentication is mutual and uses static ML-DSA-65 keys.**

- The initiator verifies the Offer signature against the responder's pinned key before encapsulating (`P2P/establishment.go:148`).
- The responder verifies the Response signature against the initiator's pinned key (`P2P/establishment.go:179`), and rejects a Hello naming an unpinned initiator before any PQC work (`P2P/connection.go:184-187`).
- Both signatures cover both identities, the network, the nonce and the ephemeral KEM key.

**KEM use.**

- The initiator encapsulates to the responder's ephemeral public key. Only the ciphertext crosses the wire.
- The responder decapsulates (`P2P/establishment.go:182`). The shared secret is never transmitted and is cleared after derivation (`P2P/establishment.go:156,187`).
- Because the KEM key is ephemeral and the long-term keys only sign, compromise of a long-term key does not expose past sessions.

**Key schedule.** (`P2P/establishment.go:272-291`)

```
transcript = SHA-256( encode(responseMsg, responseSig) )
okm        = HKDF-SHA-256( ikm = shared_secret, salt = transcript,
                           info = Suite ‖ "/traffic-and-confirmation", L = 128 )
okm        → two directional AES-256 keys, two confirmation keys
```

Confirmation tags are compared in constant time (`P2P/establishment.go:205,221`).

**Properties not provided.** Identity hiding: both public keys travel in clear in the Hello.

### 5.2 Session encryption

- AES-256-GCM, one key per direction.
- Nonce: 4 zero bytes ‖ 64-bit big-endian sequence number (`P2P/connection.go:316-320`). The receiver requires the exact next sequence (`P2P/connection.go:390`).
- The 16-byte frame header is additional authenticated data (`P2P/connection.go:308-315`).
- Maximum plaintext per record: 16 KiB (`P2P/connection.go:24`).
- **No in-session rekeying.** A direction fails after 2^20 records and the peers must reconnect (`P2P/connection.go:26,345-346,381-382`).

### 5.3 Peer admission and DoS limits

The network is closed. There is no peer discovery and **no peer scoring**; a misbehaving peer is disconnected (`CB/upstream/p2p/switch.go:367`).

| Control | Value | Kind | Source |
|---|---|---|---|
| Peer pin | full public key + exact `ip:port` + `persistent_peers` entry | code | `ENG/engine.go:260-321` |
| Inbound source filter | pinned IPs only, before any PQC work | code | `ENG/engine.go:580-590` |
| Post-handshake binding | key and IP re-checked | code | `ENG/engine.go:604-611` |
| Concurrent handshakes | 8; excess refused | code | `ENG/engine.go:47,551-556` |
| Handshake timeout | 5,000 ms (bounds 100–10,000 ms) | approved | `E05:3184`; `ENG/engine.go:264` |
| Maximum peers / pins | 64 / 64 | code | `ENG/engine.go:48`; `P2P/connection.go:23` |
| Send / receive rate | 5,120,000 B/s each | approved | `E05:3058,3076` |
| Dial timeout / maximum redial | 3 s / 60 s | approved | `E05:3148,3166` |
| Peer key ≠ validator key | enforced | code | `ENG/engine.go:519` |
| Forbidden features | PEX, seeds, libp2p, remote signer, gRPC, pprof, Prometheus, TLS | code | `ENG/engine.go:163` |
| Also refused | unconditional and private peer lists; peer counts above the maximum | code | `ENG/engine.go:202` |

Sentries and endpoints run a signer that refuses every signature (`ENG/production_binding.go:151-173`).

**Residual risk.** A host at a pinned IP can occupy the 8 handshake slots for the timeout period each.

### 5.4 Client channel

Suite: `dytallix-client-channel-v1/mlkem768/mldsa65/hkdfsha256/aes256gcm` (`CC/handshake.rs:22`).

- The client sends an ephemeral ML-KEM-768 key. The endpoint encapsulates to it and signs the offer with its published ML-DSA-65 key, context `Suite/endpoint-offer` (`CC/handshake.rs:115-134,353-360`).
- **The endpoint is authenticated; the client is anonymous by design.** Clients authenticate by signing transactions, not connections.
- Key schedule: HKDF-SHA-256 with the transcript hash as salt, 128 bytes of output (`CC/handshake.rs:141-151`). The client's confirmation is checked (`CC/handshake.rs:374-387`).
- Records: AES-256-GCM with a counter nonce, at most 2^20 records per direction (`CC/record.rs:1,17,23`).
- One request per connection. Limits: code caps of 64 connections and 4 per address (`node/consensus/pqc-http-adapter/src/channel.rs:34-35`); approved launch values 16 and 2 (`E05:3706,3724`).

### 5.5 Unauthenticated surface

One plain-HTTP status page on the sentry reports chain ID, height and block time, and returns 503 when the newest block is older than a configured age. The code bounds that age to 1 to 3,600 seconds (`node/consensus/pqc-http-adapter/src/status.rs:36`); the approved launch value is 60 seconds (`E05:3742`). Nothing the chain trusts depends on it.

### 5.6 Launch topology

One validator, pinned only to one sentry. The sentry carries the client channel (port 26670) and the status page (port 8080) (`launch/hosts/PIN_PLAN.template.json:6-34`). The validator accepts no inbound connection except from its sentry (`TRUST:15`).

---

## 6. Consensus & Finality

### 6.1 Engine

- A fork of CometBFT v0.40.0, vendored at `CB/upstream` (`CB/go.mod:7,12`; `CB/UPSTREAM.json:3`). The Tendermint state machine is upstream's; this specification has not diffed it (§12).
- Votes and proposals are signed with ML-DSA-65, deterministic, empty context (`CB/upstream/crypto/mldsa65/key.go:124-126,190`).
- The signer is a local file signer; the remote signer is removed.
- The genesis must list only `ml_dsa_65` keys (`ENG/engine.go:391-398`).

**Finality.** A block is final when committed with precommits from more than two thirds of voting power. There is no probabilistic finality and no reorganization of committed blocks.

**Fault assumption.** Safety and liveness hold while less than one third of voting power is faulty. With one validator at launch, no fault is tolerated: the validator's failure halts the chain (§9.1).

### 6.2 Timing

Approved launch values; the host-config generator copies them (`CB/cmd/dytallix-host-config/main.go:461-489`).

| Setting | Value | Source |
|---|---|---|
| `timeout_propose` / delta | 3 s / 500 ms | `E05:2672,2690` |
| `timeout_prevote` / delta | 1 s / 500 ms | `E05:2708,2726` |
| `timeout_precommit` / delta | 1 s / 500 ms | `E05:2744,2762` |
| `timeout_commit` | 4 s; `skip_timeout_commit` false | `E05:2896,2780` |
| `create_empty_blocks` / interval | true / 0 s | `E05:2914,2798` |
| `double_sign_check_height` | 0 | `E05:2852` |

**Nominal block interval: T = 5 s** (`E05:12`). This is a planning figure, not an enforced constant. The realized interval is `timeout_commit` plus one round's latency.

**Block-denominated windows.** All are exact multiples at T = 5 s.

| Window | Blocks | At T = 5 s | Source |
|---|---|---|---|
| Issuance epoch | 17,280 | 86,400 s = 1 day | `E05:2242` |
| Root control validity window (max) | 34,560 | 2 days | upgrade `E05:2031`; emergency `E05:1838`; handover `E05:2171` |
| Governance timelock | 34,560 | 2 days | `E05:1467-1521` |
| Upgrade / handover / kit notice | 120,960 | 7 days | `E05:2013,2153`; kit replacement uses the handover value (`NS/kit_replacement.rs:149`) |
| Governance deposit and voting periods | 120,960 each | 7 days each | `E05:1467-1521` |
| Evidence age (unbonding base) | 241,920 | 14 days | `E05:139-193` |
| Unbonding margin | 720 | 1 hour | `E05:139-193` |
| Transaction expiry lifetime (max) | 240 | 20 minutes | `E05:843` |

Epochs per week: 7. Epochs per 365-day year: 365.

**Consequence.** If blocks arrive faster than 5 s, every block-only window is shorter in wall-clock time, including the seven-day notice. Only unbonding also checks seconds (§6.4).

### 6.3 Block limits

| Limit | Value | Source |
|---|---|---|
| Block bytes (engine) | 1,048,576; `max_gas` −1 | `E05:2584,2602` |
| Transaction bytes | 262,144 (approved; also the code ceiling) | `E05:16`; `NS/consensus_settlement.rs:408` |
| Transactions per block | 1,000 (approved; also the code ceiling) | `E05:51`; `NS/consensus_settlement.rs:411,3374-3377` |
| Ordinary transaction bytes per block | 1,000,000 (approved) | `E05:664`; `V1SPEC` Capacity row |
| Signature checks per block | 200 (approved) | `V1SPEC` Capacity row |
| Engine mempool | 2,100 transactions; 16,000,000 bytes | `E05:2932,2950` |
| Application admission queue | 2,000 entries; 10,000,000 bytes; 2,000 signature checks (approved) | `E05:1168-1204`; `V1SPEC` Capacity row |

The admission queue refuses when full; it does not evict.

### 6.4 Validator lifecycle

**Set size.**

- `max_active` = 16 (approved launch value, `E05:121`), enforced as the size of the registered set (`NS/runtime/validator_lifecycle.rs:490,648`). There is no ranking and no standby set.
- Governance may move `max_active` within [4, 32] (`E05:1749`; `NS/governance_actions.rs:160-163`).
- The hard code bound is 64 (`NS/runtime/validator_lifecycle.rs:50`; `ENG/engine.go:384`). Exceeding 32 requires a root-signed upgrade.

**Registration is permissioned.** The actor must be in `approved_operators` (`NS/runtime/validator_lifecycle.rs:1354-1361`) and supply an ML-DSA-65 possession proof over a message prefixed `dytallix-validator-key-proof-v1\0` (`NS/runtime/validator_lifecycle.rs:303-333`). Governance's validator-registry action class manages the approved set.

**Activation.** A registration or key rotation at height H takes effect at H + 2 (`NS/runtime/validator_lifecycle.rs:1277-1279`).

**Self-bond.** Minimum 100,000 DGT (approved launch value, `E05:103`; governed within [10,000, 1,000,000] DGT). An owner unbonding below it removes the validator (`NS/runtime/validator_lifecycle.rs:1333-1334`).

**Unbonding.** An unbond requested at height H takes effect at H + 2. Its last exposure height `h_last` is H + 1, with `t_last` that block's time (`NS/runtime/validator_lifecycle.rs:175-183`). It is withdrawable when all hold (`NS/runtime/validator_lifecycle.rs:186-195`):

```
height > h_last + 241,920 + 720
time   > t_last + 1,209,600 s + 3,600 s
no unsettled penalty applies to it
```

**Launch set.** One validator run by the founder, behind one sentry (`TRUST:15`).

### 6.5 Penalties and evidence

| Fault | Consequence | Source |
|---|---|---|
| Duplicate vote (first offence) | `floor(amount × 1 / 20)` deducted from every owner's stake bonded to the validator at the fault height, delegated and vesting-locked stake included. Validator is removed permanently; its key is never reused. | `NS/runtime/penalty_custody.rs:204-218,919-923,968-975`; `E05:211,229` |
| Light-client attack | Evidence is forwarded and recorded. No penalty. | `CB/cmd/dytallix-comet-bridge/misbehavior.go:34-42`; `NS/runtime/penalty_custody.rs:63-67` |
| Downtime | **Not implemented.** No jailing. | — |

- The penalty activates at H + 2 (`NS/runtime/penalty_custody.rs:897-899`).
- Penalized DGT moves to an escrow that no transaction can spend. DGT is not burned (§8.2).
- The engine's evidence-age parameters must equal the application's at InitChain (`NS/bin/consensus_stdio.rs:208-224`).

### 6.6 On-chain governance v1

Governance is part of v1 and runs from height 1 (derived, `E05:1352`).

| Parameter | Value | Source |
|---|---|---|
| Voting weight | bonded stake at the parent block; no vote delegation | `V1SPEC` Governance row |
| Threshold arithmetic | `required(total, bps) = ceil(total × bps / 10000)` | `NS/runtime/governance_store.rs:119-130` |
| Quorum | `turnout ≥ required(total_weight, 3340)`; abstentions count toward turnout | `NS/runtime/governance_store.rs:171-173`; `V1SPEC` |
| Approval | `yes ≥ required(decisive, 5000)`, where `decisive = yes + no + no_with_veto`; **an exact tie passes**. A ballot with no decisive vote fails | `NS/runtime/governance_store.rs:163-168,174,176` |
| Veto | fails if `no_with_veto ≥ required(decisive, 3340)` | `NS/runtime/governance_store.rs:175`; `V1SPEC` |
| Deposit | 10,000 DGT, refunded at every outcome | `V1SPEC` |
| Deposit / voting / timelock | 120,960 / 120,960 / 34,560 blocks | `E05:1467-1521` |

**Scope.** Two action classes only: bounded parameter changes (the ordinary fee profile, `min_self_bond`, `max_active`) and the validator registry. Everything else changes only by root-signed upgrade.

---

## 7. State Machine & Native Transaction Types

### 7.1 Transaction families

Top-level wire enum `WireTransaction` (`NS/consensus_settlement.rs:565-594`):

| Variant | Purpose | Authorization |
|---|---|---|
| `OrdinaryV2` | Transfers, data, dead-man's-switch, staking, validator lifecycle | Account ML-DSA-65 |
| `OrdinaryV3` | V2 actions plus governance | Account ML-DSA-65 |
| `Recovery` | Account rotation, guardians, recovery policy | Recovery rules (`PT/recovery.rs`) |
| `EpochObservation` | Utilization observation; proposer-derived, submissions refused | Protocol (`NS/consensus_settlement.rs:5775-5777`) |
| `EmergencyControl`, `UpgradeControl`, `HandoverControl`, `KitReplacement` | Root controls | 3-of-5 SLH-DSA (§4.4) |

**Ordinary actions.**

- V2 (`PT/ordinary.rs:122-176`): `Send`, `Data`, `DmsRegister`, `DmsPing`, `DmsClaim`, `RewardBond`, `RewardBeginUnbond`, `RewardClaim`, `ValidatorRegister`, `ValidatorRotateKey`, `ValidatorExit`, `ValidatorWithdraw`.
- V3 additions (`PT/ordinary_v3.rs:209-222`): `GovernanceProposal`, `GovernanceDeposit`, `GovernanceVote`.

No variant deploys or invokes user code.

### 7.2 Serialization

- **Outer transport:** JSON, with the signed envelope base64-encoded (`NS/consensus_settlement.rs:2670-2745`). Root controls are the exception: they are not part of the JSON enum and are decoded from the raw transaction bytes first (`NS/consensus_settlement.rs:577-592,2675-2679`).
- **Signed bytes:** a custom length-prefixed binary encoding (`PT/ordinary.rs:527-549`), not bincode, Borsh or protobuf.

### 7.3 Signed body and replay protection

Signing input (`PT/ordinary.rs:10,527-547`). Ordinary v3 uses the same prefix and layout with version 3 (`PT/ordinary_v3.rs:12-13,653-654`):

```
"DYTALLIX/ACCOUNT-TRANSACTION\0"
‖ version (u16)
‖ network (u8) ‖ chain_id ‖ genesis_digest
‖ account_id ‖ authorization_generation (u64) ‖ spending_nonce (u64) ‖ key
‖ expiry_height (u64)
‖ ordinary_fee_contract_version (u16) ‖ fee_profile_version (u64) ‖ fee_profile_digest
‖ fee_denomination (u8) ‖ maximum_fee (u128) ‖ gas_limit (u64)
‖ memo ‖ action_count (u16) ‖ actions
```

The signature is pure ML-DSA-65 over these bytes with an empty FIPS context (`RC/ordinary.rs:91-92,107`).

Acceptance rules (`NS/ordinary_authority.rs:426-446`):

- network, chain ID and genesis digest equal the chain's;
- the named key and `authorization_generation` are the account's active ones;
- `spending_nonce` equals the account's next nonce exactly, which then increments by one;
- `height < expiry_height`, and the expiry is within `max_expiry_lifetime` (240 blocks, `E05:843`).

A signature is therefore bound to one chain, one genesis, one account state and one nonce.

### 7.4 Identifiers

| Identifier | Definition | Source |
|---|---|---|
| Transaction ID | SHA3-256(signing bytes) | `PT/ordinary.rs:22-24,579-583` |
| Envelope hash | SHA3-256(wire encoding) | `PT/ordinary.rs:22-24,579-583` |
| Engine transaction hash | SHA-256(raw bytes) | `CB/upstream/types/tx.go:29-30` |

### 7.5 State commitment

- **Store:** RocksDB (`node/dytallix-fast-launch/node/Cargo.toml:20`).
- **Tree:** Jellyfish Merkle tree, `jmt` =0.12.0. Key hash = SHA3-256(key); leaf = SHA3-256(value); version = block height (`NS/state_tree.rs:4-8,33-39`). Committed key prefixes are listed at `NS/consensus_settlement.rs:1956-1976`; three individual keys (the mode key, the chain ID and the withheld-fee counter) and, when governance is enabled, the governance prefix are also committed (`NS/consensus_settlement.rs:1978-1990`).
- **App hash:** (`NS/consensus_settlement.rs:1931-1935,2146-2148`; `PT/state_proof.rs:18-19,149-167`)

```
height > 0:  app_hash = SHA-256( "dytallix-cometbft-app-v1"     ‖ JSON( (hex(state_root), anchor) ) )
height = 0:  app_hash = SHA-256( "dytallix-cometbft-genesis-v1" ‖ JSON( hex(state_root) ) )
```

- **Value encodings are mixed:** canonical JSON for most records (`NS/consensus_settlement.rs:1937-1943`), bincode v1 for pools and events (`NS/block_lifecycle.rs:145,211`; `NS/settlement.rs:137`), and big-endian integers for heights (`NS/block_lifecycle.rs:122`). A per-prefix encoding table is open (§12).
- Balance queries are proof-backed against the state root.

### 7.6 Numeric model

All consensus arithmetic is integer.

- Balances are `u128` base units (`NS/state/mod.rs:17`), carried as decimal strings on the wire (`PT/ordinary.rs:107-108,126-127`).
- The emission controller uses `i128` intermediates with a fixed scale of 10^6 (`AE/lib.rs:15,224`).
- **No `f32` or `f64` occurs on the consensus path.** Floating point appears only in metrics, CLI tools and upstream logging (`NS/app_metrics.rs`; `CB/internal/metricsfile/metricsfile.go`; `CB/upstream/types/vote_set.go:622-624`).
- Every division is a floor division, and every remainder has a named owner (§8.4).

---

## 8. Tokenomics, Fee Mechanics & Monetary Policy

### 8.1 Two tokens

| | DGT | DRT |
|---|---|---|
| Role | Stake, governance weight, validator self-bond | Fees and rewards |
| Base unit | `udgt`, wire code 1 | `udrt`, wire code 2 |
| Decimals | 6 (1 token = 1,000,000 base units) | 6 |
| Supply | Fixed: 1,000,000,000 DGT | Uncapped: bootstrap + emitted − burned |
| Minted after genesis | Never | Every block |
| Burned | Never | Every fee |

Source: `PT/units.rs:3-11`; `PT/ordinary.rs:76-82`.

### 8.2 DGT genesis distribution

`DGT_TOTAL_UDGT = 1,000,000,000,000,000` (`NS/genesis_build.rs:65`; the same total is defined in `PT/units.rs:10-11`). The genesis builder enforces that account balances sum to exactly this (`NS/genesis_build.rs:582-590`).

Approved distribution (`TRUST:17`; `launch/DGT_TOKENOMICS.md:22-30`):

| Bucket | Share | DGT | Holder at genesis |
|---|---|---|---|
| Ecosystem growth | 30% | 300,000,000 | Founder, one public account |
| Team and advisors | 20% | 199,900,000 | Founder, one public account |
| — root key holders | (from Team) | 100,000 | Five holders, 20,000 each, unlocked |
| Public sale | 15% | 150,000,000 | Founder, one public account |
| Private sale | 15% | 150,000,000 | Founder, one public account |
| Reserve | 20% | 200,000,000 | Founder, one public account |

**What is and is not enforced.**

- **Enforced by code:** the total only. The builder has no per-bucket check.
- **Not enforced:** the percentages, which are an approved input to the genesis build, verifiable by anyone once the genesis is published.
- **Custody:** the founder holds 99.99% of DGT at genesis. There are no vesting contracts, because v1 has no contract runtime. Each bucket is an ordinary account; every movement out of it is a public transfer, and nothing in the protocol prevents the founder from moving it (`TRUST:17`).
- **Native time locks:** the launch record states that there is no vesting at launch and that only unlocked balances are imported (`launch/DGT_TOKENOMICS.md:31`). The genesis builder nevertheless supports a `LinearAfterCliff` lock on genesis balances (`NS/genesis_build.rs:377,566`), and the rehearsal fixtures apply it to the team bucket. The record and the code disagree on whether the lock is built (§12).

The treasury is a separate founder-held account, publicly listed.

### 8.3 Fees

Fees are paid in DRT only (`PT/ordinary_fees.rs:89-92`).

```
fee = max(gas_used, minimum_gas) × gas_price            (u128, checked multiply)
```

Source: `NS/ordinary_fee_settlement.rs:778-780`. There is no division, so no rounding.

- **Charged on failure too.** Failed and out-of-gas transactions pay.
- **Signed cap.** `gas_limit × gas_price ≤ maximum_fee ≤ max_fee_cap` (`PT/ordinary_fees.rs:132-138`).
- **Gas** is the sum of metered components: overhead, wire bytes, read and write bytes, per-action cost, signature verification and receipt (`NS/ordinary_meter.rs:366,511-512,612,674,708,743,769`).
- **Approved launch values:** `gas_price` = 10 udrt per gas; `minimum_gas` = 100,000 (`E05:592,610`). The floor is 10 × 100,000 = 1,000,000 udrt = **1 DRT**.
- **No tips and no priority ordering by fee.**
- Governance may change the fee profile within genesis bounds that keep a reference basic Send between 0.1 and 10 DRT.

**Burn.** 100% of every fee is burned. No share goes to validators, the proposer or the treasury.

1. The fee is debited from the payer and added to `withheld_udrt` (`NS/ordinary_fee_settlement.rs:787-808`).
2. At the end of the block, `burn_withheld_fees()` moves the whole amount to the burned total (`NS/consensus_settlement.rs:6683-6685`; `NS/settlement.rs:142-153`).

The account-creation fee and recovery fees (`gas_used × gas_price`, `NS/recovery_fees.rs:1118-1129`) follow the same path.

### 8.4 DRT emission

**Controller.** Evaluated once per epoch, integer only (`AE/lib.rs`). With `SCALE = 1,000,000`:

```
utilization_ppm = min( used_bytes × 1,000,000 / (epoch_blocks × max_block_bytes), 1,000,000 )
error           = target_ppm − utilization_ppm                       (signed)
term(g, v)      = (g as i128) × (v as i128) / (SCALE as i128)        (truncates toward zero)
unclipped       = base + term(P, error) + term(I, integral) + term(D, derivative)
emission        = clamp( unclipped, min_udrt, max_udrt )
```

Sources: `AE/lib.rs:15,189,224-230`; `NS/consensus_settlement.rs:3335-3344`.

**Approved launch parameters** (`E05:2242-2548`), in udrt per epoch:

| Parameter | Value |
|---|---|
| `epoch_blocks` | 17,280 |
| `base` = `max_udrt` | 17,280,000,000,000 |
| `min_udrt` | 8,640,000,000,000 |
| `P` | 17,280,000,000,000 |
| `I`, `D` | 0 |
| `target_ppm` | 500,000 |

**Resulting schedule.** Per block, in DRT:

| Epoch utilization u | Emission per block |
|---|---|
| u ≤ 50% | 1,000 |
| 50% < u < 100% | 1,000 − 1,000 × (u − 50%) (linear) |
| u = 100% | 500 |

- Emission **falls** as utilization rises. Higher utilization also burns more fees, so both effects reduce net issuance under load.
- With I = D = 0 and the volatility input hard-coded to 0 (`NS/consensus_settlement.rs:3335-3344`), the controller is purely proportional. Its integral, derivative, volatility-damping (`AE/lib.rs:210-217`) and hard-regime branches are unreachable under these parameters.
- **Upper bound.** 1,000 × 17,280 × 365 = 6,307,200,000 DRT per 365 days at T = 5 s. There is no cap on DRT supply.
- **Genesis bootstrap.** 1,000,000 DRT in named accounts (`E05:2566`); the builder requires account DRT to equal it (`NS/genesis_build.rs:591-600`).

**Epoch split.** For epoch emission `e` (`NS/runtime/issuance_timing.rs:136-146`):

```
v = e × 4 / 10          validators
s = e × 3 / 10          stakers
t = e × 3 / 10          treasury
r = e − v − s − t       issuance reserve (floor remainders)
```

**Per-block release.** A pool `p` over `n` = 17,280 blocks pays, at block offset `o` within the epoch (`NS/runtime/issuance_timing.rs:170-181`):

```
p / n + (1 if o < p mod n else 0)
```

The epoch index of height `h` is `(h − 1) / n` (`NS/runtime/issuance_timing.rs:411-412`). The per-block amounts sum to exactly `p`.

### 8.5 Reward accounting

- **Validator share.** Each block's amount is divided by voting power among active validators and credited to each operator's owner: `floor(budget × power / total_power)` (`NS/runtime/validator_lifecycle.rs:893-908`; `NS/block_lifecycle.rs:208`).
- **Staking share.** `floor(budget × weight / total)` per owner, computed by 128-bit long division (`NS/runtime/reward_allocation.rs:43-74`). Eligible stake is stake bonded to an active validator (`NS/runtime/reward_runtime.rs:369-382`).
- **Remainders.** For the staking share, floor remainders go to `rounding_reserve`, and a block with no eligible stake pays to `inactive_reserve` (`NS/runtime/reward_runtime.rs:413-423`). For the validator share, floor remainders, and the whole amount when every weight is zero, go to the validator payout reserve (`NS/runtime/reward_runtime.rs:329-339`).
- **No reward index.** Liabilities are per-owner `unpaid` balances. One `RewardClaim` pays both shares with checked subtraction (`NS/settlement.rs:243-260`).
- **No commission.** Owners bond to a validator; validators take no cut.
- **Treasury and issuance reserve.** Credited each block (`NS/block_lifecycle.rs:92-118`). **No transaction debits them in v1**, so they accumulate until a root-signed upgrade adds a spend path.

### 8.6 Supply invariants

Maintained across every block transition (`V1SPEC`, "Permanent and upgradeable state"):

1. DGT supply = 1,000,000,000 DGT at all times.
2. DRT supply = bootstrap + emitted − burned.
3. Supply equals the sum of disjoint custody categories: liquid, locked, bonded, reward pools, penalty escrow, treasury, and rounding and inactive reserves.
4. A block either commits all of its state changes or none.

---

## 9. Mainnet v1 Trust Model & Operational Security

This section restates `launch/TRUST_MODEL.md`. That file is authoritative.

### 9.1 What a user trusts at launch

| Area | At launch | Limits |
|---|---|---|
| **Validators** | One validator, run by the founder, behind one sentry that also serves clients. Two hosts in all. | No fault tolerance and no decentralization. If the validator fails, the chain pauses. The founder alone decides what enters blocks. A flood on the sentry cuts the validator off from clients. |
| **Root controls** | Five people, the founder and four others, each hold one kit. Any three act. | No one or two holders can sign a genesis, upgrade or freeze. Three holders acting or coerced together can. Holders are not named publicly. |
| **Tokens** | The founder holds 99.99% of DGT in public bucket accounts and the treasury. | Movements are visible. Nothing prevents them. Root holders control the chain, not the buckets. |
| **Review** | Agentic (AI) assessment, labeled as such; a 30-day freeze and public bug review with a DGT bounty; founder sign-off against a written checklist. | **The code has not been independently audited by an outside firm.** A third-party security audit (Hashlock) is planned and this specification is its reference document; as of this draft no scope, contract or date is on record, and the repository's current record states that none is engaged (`launch/approvals/P01_E06_NO_INDEPENDENT_REVIEW_2026-11-13.json`). Until an audit report is published, treat the code as unaudited. |
| **Operations** | Founder, best effort, alerted 24/7; one backup person for unacknowledged severity-1 alerts. | Goals, not commitments: a block in 99.5% of minutes, a working endpoint in 99.0% of minutes. |
| **Hosting** | Two cloud servers at one provider, in different countries. Daily encrypted backups at a second provider. | A provider-wide failure or account suspension halts the chain and can lose blocks since the last backup. |
| **History** | One archive node; monthly offline export. | One party holds full history. |

### 9.2 What does not depend on launch size

- **Cryptography.** ML-DSA-65, ML-KEM-768 and SLH-DSA root controls, with no classical fallback.
- **Reproducible builds.** The release and the genesis can be rebuilt from source and compared byte for byte.
- **Published configuration.** The genesis, the network identity and the pin plan's digests.

### 9.3 Progressive decentralization

| Step | Mechanism | Authority |
|---|---|---|
| 1 → 16 validators | On-chain registration by approved operators | Governance (validator registry) |
| 16 → 32 validators | Raise `max_active` within [4, 32] | Governance (parameter change) |
| > 32 validators | Change the genesis bound | Root-signed upgrade |
| Replace a kit or holder | Kit replacement control, public for 120,960 blocks | Three upgrade keys |
| Distribute tokens | Public transfers from bucket accounts | Founder |

### 9.4 Self-declared qualification status

The source marks itself as not yet production-qualified. An auditor should treat these as open:

- `P2P/establishment.go:1-2,25-29` labels the transport experimental with production blocked.
- `ENG/engine.go:623` reports `production_qualified: false` and `classical_executable_exclusion_complete: false`.
- `CB/cmd/dytallix-pqc-engine/main.go:133-135` makes `--production` always fail; the production profile is selected by build tag (`ENG/engine.go:404-409`).
- `CB/UPSTREAM.json:10-19` is stale: it describes a legacy X25519/Ed25519 loopback profile that the code no longer contains.
- `launch/GENESIS_MANIFEST.json:14-17` is `DRAFT_INCOMPLETE`, `valid_for_mainnet: false`.

### 9.5 Planned audit scope

Proposed scope for the planned third-party audit (§9.1). It is a proposal, not an agreed engagement.

| Priority | Component | Paths |
|---|---|---|
| 1 | Peer transport and client channel | `P2P/`, `ENG/`, `CC/` |
| 1 | Root authorization and threshold logic | `RA/`, `NS/upgrade/`, `NS/emergency_freeze.rs`, `NS/kit_replacement.rs`, `NS/root_genesis/` |
| 1 | Transaction authorization and replay | `PT/ordinary*.rs`, `RC/`, `NS/ordinary_authority.rs` |
| 2 | Fee, emission and reward arithmetic | `AE/`, `NS/ordinary_fee_settlement.rs`, `NS/runtime/issuance_timing.rs`, `NS/runtime/reward_*.rs` |
| 2 | Penalties, validator lifecycle, governance | `NS/runtime/penalty_custody.rs`, `NS/runtime/validator_lifecycle.rs`, `NS/runtime/governance_*.rs` |
| 2 | CometBFT fork delta against v0.40.0 | `CB/upstream/`, `CB/PQC_BUILD_BOUNDARY.md` |
| 3 | State tree and proofs | `NS/state_tree.rs`, `PT/state_proof.rs` |
| 3 | Genesis builder | `NS/genesis_build.rs` |

Out of scope for v1: `contracts/` and `pqc/` (§10.5).

---

## 10. Ecosystem Surfaces (Off-Chain)

Informative. None of these is part of consensus.

### 10.1 `dytallix-sdk` and CLI

The Rust SDK and the `dytallix` CLI live in `sdk/`. The CLI is the launch wallet: key creation, an encrypted keystore (Argon2id + AES-256-GCM, `sdk/crates/dytallix-sdk/src/keystore.rs:534-557`), signing, and receipts over the client channel with state-proof-checked balances.

Known divergences from the node, to fix before release:

- A default `compatibility` feature links Round-3 `pqcrypto_sphincsplus` (SHAKE-192s), a different scheme and parameter set from the root's FIPS 205 SHAKE-256s (`sdk/crates/dytallix-core/Cargo.toml:10-11`).
- `DAddr::from_public_key` still implements the legacy BLAKE3 address (`sdk/crates/dytallix-core/src/address.rs:32,50-61`). This SDK type is the only place the name `DAddr` appears. The node's V1 address (§4.1) is reached through vendored protocol types.
- The default chain ID is `dyt-local-1` (`sdk/crates/dytallix-sdk/src/transaction.rs:13`).

### 10.2 QuantumSentinel

An open-source scanner that discovers quantum-vulnerable cryptography in websites, repositories and files, builds an evidence-backed cryptographic bill of materials (CBOM), and prioritizes migration. Available as a hosted scan and a local application. Status: alpha. Source: `DytallixHQ/QuantumSentinel`.

### 10.3 QuantumLink

Post-quantum mesh connectivity with verifiable peer identity. Devices connect directly where possible and through a relay otherwise; sessions are established with NIST post-quantum algorithms. Identity may be anchored on-chain; traffic never touches the chain. Status: in development, pilots only. The public repository carries the design, not source.

### 10.4 QuantumVault

Client-side file encryption with post-quantum key encapsulation protecting the file keys, plus a signed verification record of each file's hash. The deployment decides key custody and storage location. Status: demo and early access. The public repository carries the design, not source. QuantumVault is not a bridge and holds no cross-chain assets.

### 10.5 Repository components outside the v1 chain

- **`pqc/`** is a standalone crate built on Round-3 `pqcrypto-*` libraries (Dilithium3/5, Falcon-1024, Kyber1024, SPHINCS+). The node does not depend on it. Its manifest describes it as ML-DSA, FN-DSA, SLH-DSA and ML-KEM, which is inaccurate (`pqc/Cargo.toml:6`; `pqc/src/lib.rs:11-15`).
- **`contracts/`** holds reference WASM contracts. Nothing in it runs on the chain (`contracts/README.md`).

---

## 11. Changes From the v1.0 Papers

| Topic | Papers | Mainnet v1 |
|---|---|---|
| Consensus | VRF sortition, LMD-GHOST, BFT checkpoints | CometBFT v0.40.0 fork, instant finality |
| Timebase | 2 s slots, 100-slot epochs | ~5 s blocks, 17,280-block issuance epochs |
| Execution | WASM VM with PQC precompiles | Native transactions only; no precompiles |
| Hashing, addresses | BLAKE3 | SHA3-256; Bech32m `dytallix1…` |
| Transport cipher | ChaCha20-Poly1305 | AES-256-GCM |
| Fees | Dimensional gas, partial burn | Single gas price, 100% burn |
| Emission | PID controller rising with load | Proportional, falling from 1,000 to 500 DRT per block |
| Slashing | Up to 100% | 5% on first duplicate vote, permanent removal |
| Governance | Broad on-chain scope | Two action classes; root upgrade for everything else |
| Validators | Open set | 1 at launch; permissioned registration; cap 16, governable to 32 |
| Product modules | Five named modules, all retired | QuantumSentinel, QuantumLink, QuantumVault |

The following paper mechanisms are withdrawn and are not planned: the proof-triggered automatic signature revoker, delegated signing envelopes for constrained devices, the threshold-ECDSA bridge, and the enclave-attested hybrid.

---

## 12. Open Items

Unresolved in the source at commit `8bbfd44`. None is guessed at above.

**Launch inputs that do not yet exist.**

1. The mainnet genesis: account addresses, bucket rows, DRT bootstrap recipients, validator record, genesis time and signed digest. `launch/genesis/` holds only `IDENTITY.json` and an empty `PROPOSALS.json`.
2. `launch/DGT_TOKENOMICS.md:31` says no vesting at launch and that production vesting is not built. The genesis builder implements a `LinearAfterCliff` lock and the rehearsal fixtures apply it to the team bucket. The record or the fixtures should be corrected.
3. Whether the four operators' and five holders' DGT come from Reserve or from Team. The rehearsal fixture takes operator self-bonds from Reserve (199.6M).

**Behavior not yet established from source.**

4. Whether `fips204` 0.4.6 `try_sign` is hedged (crate source not vendored).
5. The delta between `CB/upstream` and upstream CometBFT v0.40.0 consensus logic.
6. Whether `OrdinaryV2` remains accepted once the governance (V3) profile is configured. `RC/ordinary_v3.rs:1` carries a stale header reading "No consensus activation", while `NS/consensus_settlement.rs` routes V3.
7. The exact finalize-block ordering: fee burn, emission, rewards, penalties, validator updates.
8. Per-prefix state value encodings (§7.5), and the byte layout of recovery and root-control envelopes.
9. Enforcement of governance parameter bounds; dead-man's-switch (`Dms*`) semantics.
10. The code location of the 200-signature block limit and the admission-queue constants.

**Inconsistencies to correct in the repository.**

11. `V1SPEC` says an empty block every 5 s; the approved `create_empty_blocks_interval` is 0 s.
12. The mainnet algorithm allow-list is a genesis-profile input (`NS/genesis_build.rs:225,825`), and wire tables still name `mldsa87` and a legacy Dilithium5 code (`PT/ordinary.rs:28`; `PT/address.rs:39-53`) for which no verifier exists.
13. Profile-name constants reading "local-qualification" (`NS/runtime/validator_lifecycle.rs:12`; `NS/runtime/penalty_custody.rs:14`).
14. Unchecked arithmetic sites that appear bounded but should be checked or proven: `NS/runtime/issuance_timing.rs:138-140`, `NS/runtime/governance_store.rs:125`, `NS/runtime/penalty_custody.rs:929`, `AE/lib.rs:198,213,230`.
15. The SDK divergences in §10.1 and the stale manifests in §9.4.
17. `node/Cargo.lock:1624-1692` lists `wasm-bindgen`, `wasm-encoder` and `wasmparser`. The node manifest declares no WASM dependency and no code path executes WASM, but which crate pulls these entries in was not traced.
18. Stated here from the launch documents and not confirmed in code: that penalized DGT cannot be spent by any transaction, that a governance deposit is refunded at every outcome, that no transaction debits the treasury pool or the reserves, and that the root helper's digest pin is enforced.
16. The audit record. `launch/TRUST_MODEL.md`, `V1SPEC` and the 13 November 2026 approval state that there is no independent audit. If the planned audit (§9.1) proceeds, those files need a new dated approval and matching wording.

---

## Appendix A — Post-v1 Roadmap & Research (v2+)

Nothing in this appendix is implemented in v1 or committed to a date. Each item requires a root-signed upgrade with the notice period of §4.4.

- **Contract runtime.** A WASM execution layer based on `contracts/` (`dytallix-contracts`). A design constraint for any precompile set: no interface may accept a private key as an argument, since transaction inputs are public.
- **Validator expansion beyond 32,** including open registration, a ranked active set with standby validators, and downtime accountability.
- **Governance handoff.** Moving upgrade, freeze and resume authority from the 3-of-5 root kits to on-chain governance, and retiring the kits.
- **Treasury spending.** A governed debit path for the treasury and issuance-reserve pools.
- **Fee market.** Demand-responsive gas pricing and prioritization. An external data feed would be a new trust assumption and needs its own specification.
- **Transport.** In-session rekeying; a SHA-384 or SHA3-256 transcript and key schedule to match category 3; identity hiding for peers.
