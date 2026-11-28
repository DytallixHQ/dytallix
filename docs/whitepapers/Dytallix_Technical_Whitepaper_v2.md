# Dytallix Technical Whitepaper

**Version 2.0 — Mainnet v1 Architecture (draft) · 28 November 2026 · Network: `dytallix-mainnet-1`**

## Abstract

This paper specifies the cryptography, identity, networking, consensus and data structures of Dytallix mainnet v1. It is derived from `SPECIFICATION.md`, which cites the source file for every parameter; section references of the form *Spec §n* point there. Where this paper and the specification disagree, the specification is right.

Companion papers:

- **Foundational Whitepaper v2.0**: motivation, trust model and roadmap.
- **Tokenomics Whitepaper v2.0**: all economic mechanics. This paper states no supply, issuance or fee formulas.

**Status.** Mainnet has not launched. The code has not been independently audited; a third-party audit is planned and not engaged. Parameters marked *launch value* are approved genesis inputs that bind once the genesis is built and signed.

## Document Status & Changelog (v1.0 → v2.0)

- **Canonical alignment.** Every architectural, mathematical and economic claim is synchronized with the `dytallix-mainnet-1` codebase, `SPECIFICATION.md` and `launch/TRUST_MODEL.md`. Those sources govern where this paper differs from them.
- **Key updates in this paper.**
    - **Standards.** Cryptographic definitions follow the final NIST FIPS 203, 204 and 205 texts. The ML-DSA rejection-sampling and verification description is corrected.
    - **Security estimates.** The classical and quantum Core-SVP figures are corrected; for a given block size the quantum estimate is the lower one.
    - **Consensus.** VRF sortition with fork choice and checkpoints is replaced by a CometBFT v0.40.0 fork with immediate finality. The timebase is a nominal 5-second block and a 17,280-block epoch.
    - **Execution.** There is no virtual machine and no precompile set in v1. Transactions are native actions.
    - **Hashing and addresses.** SHA3-256 and SHA-256 replace BLAKE3. Addresses are Bech32m with the `dytallix` prefix. There is no commit-reveal step for public keys.
    - **Transport.** The peer handshake is mutually authenticated with static ML-DSA-65 keys, and records use AES-256-GCM.
    - **Root authority.** The 3-of-5 SLH-DSA-SHAKE-256s control plane and its signed-message format are documented.
    - **Removed.** Delegated signing, automatic signature revocation, threshold-ECDSA bridging and enclave-based hybrids.
- **Supersession.** Version 2.0 supersedes and retires the January 2026 v1.0 research drafts, which are archived unchanged in `docs/archive/v1-jan-2026/`.

---

## 1. System model

### 1.1 Components

| Layer | Component |
|---|---|
| Accounts | Stable 32-byte account identifiers with ML-DSA-65 keys, rotation and recovery |
| Peer transport | Mutually authenticated ML-KEM-768 key establishment; AES-256-GCM records |
| Client channel | Endpoint-authenticated ML-KEM-768 key establishment; AES-256-GCM records |
| Consensus | Fork of CometBFT v0.40.0 with ML-DSA-65 votes and proposals |
| Execution | Native transaction state machine in Rust |
| State | Jellyfish Merkle tree over SHA3-256 |
| Root authority | 3-of-5 SLH-DSA-SHAKE-256s |

### 1.2 Adversary

The adversary is assumed to:

- hold a cryptographically relevant quantum computer, and therefore break discrete-log and factoring-based schemes;
- record all network traffic indefinitely (harvest now, decrypt later);
- control the network between honest nodes, subject to eventual delivery;
- corrupt validators holding less than one third of voting power.

The last assumption is vacuous at launch: with one validator, no validator fault is tolerated (§6.4).

### 1.3 Non-goals of v1

- No general-purpose virtual machine. Transactions are a fixed set of native actions. There are no precompiles.
- No cross-chain bridge and no external oracle.
- No peer discovery; the network is closed and pinned.
- No downtime penalty and no jailing.

---

## 2. Cryptographic primitives

### 2.1 Inventory

| Use | Algorithm | Standard |
|---|---|---|
| Account, validator, peer and endpoint signatures | ML-DSA-65 | FIPS 204 |
| Transport key establishment | ML-KEM-768 | FIPS 203 |
| Root authority signatures | SLH-DSA-SHAKE-256s | FIPS 205 |
| Record encryption | AES-256-GCM | SP 800-38D |
| Key derivation | HKDF-SHA-256 | RFC 5869 |
| State tree, transaction ID, account ID | SHA3-256 | FIPS 202 |
| Application hash, engine hashes, transcripts | SHA-256 | FIPS 180-4 |
| Root artifact digest | SHA-512 | FIPS 180-4 |

All three public-key algorithms are the final FIPS versions, not Round-3 candidates. No classical public-key algorithm is present in any release binary. BLAKE3 is not a consensus primitive in v1.

### 2.2 Sizes

| Object | Bytes |
|---|---|
| ML-DSA-65 public key | 1,952 |
| ML-DSA-65 secret key | 4,032 |
| ML-DSA-65 signature | 3,309 |
| ML-KEM-768 encapsulation key | 1,184 |
| ML-KEM-768 ciphertext | 1,088 |
| ML-KEM-768 shared secret | 32 |
| SLH-DSA-SHAKE-256s public key | 64 |
| SLH-DSA-SHAKE-256s secret key | 128 |
| SLH-DSA-SHAKE-256s signature | 29,792 |

---

## 3. Lattice foundations

### 3.1 Rings

Both lattice schemes work in a ring of the form

$$R_q = \mathbb{Z}_q[X]/(X^{256}+1),$$

with different moduli and, as a result, different arithmetic.

| | ML-DSA-65 | ML-KEM-768 |
|---|---|---|
| Modulus $q$ | $8{,}380{,}417 = 2^{23} - 2^{13} + 1$ | $3{,}329$ |
| Congruence | $q \equiv 1 \pmod{512}$ | $q \equiv 1 \pmod{256}$, $q \not\equiv 1 \pmod{512}$ |
| Root of unity | primitive 512th root, $\zeta = 1753$ | primitive 256th root, $\zeta = 17$ |
| Factorization of $X^{256}+1$ | 256 linear factors | 128 irreducible quadratic factors |
| NTT | full, 256 degree-0 residues | incomplete, 128 degree-1 residues |
| NTT-domain product | coefficient-wise | 128 products of linear polynomials |
| Secret distribution | uniform on $[-\eta, \eta]$ | centered binomial $\mathrm{CBD}_\eta$ |

A primitive $2n$-th root of unity is needed for $X^n + 1$ to split completely. ML-DSA's modulus has one for $n = 256$; ML-KEM's does not, so its transform stops one level early.

Throughout, $\lVert \cdot \rVert_\infty$ is the largest absolute value of any coefficient, taken with centered representatives modulo $q$.

### 3.2 Module-LWE

Let $\chi$ be a distribution over $R_q$ with small coefficients. For $\mathbf{A} \leftarrow R_q^{k \times \ell}$ uniform, $\mathbf{s} \leftarrow \chi^{\ell}$ and $\mathbf{e} \leftarrow \chi^{k}$:

- **Decision $\mathrm{MLWE}_{k,\ell,\chi}$:** distinguish $(\mathbf{A},\ \mathbf{A}\mathbf{s} + \mathbf{e})$ from $(\mathbf{A},\ \mathbf{u})$ with $\mathbf{u} \leftarrow R_q^{k}$ uniform.
- **Search:** recover $\mathbf{s}$ from $(\mathbf{A},\ \mathbf{A}\mathbf{s} + \mathbf{e})$.

Key recovery in both ML-DSA and ML-KEM reduces to Module-LWE.

### 3.3 Module-SIS

- **$\mathrm{MSIS}_{k,\ell,\gamma}$:** given $\mathbf{A} \leftarrow R_q^{k \times \ell}$ uniform, find a nonzero $\mathbf{x} \in R_q^{\ell + k}$ with $[\,\mathbf{A} \mid \mathbf{I}_k\,]\,\mathbf{x} = \mathbf{0}$ and $\lVert \mathbf{x} \rVert_\infty \le \gamma$.

Unforgeability of ML-DSA reduces to Module-SIS, and in the quantum random-oracle model to the related SelfTargetMSIS problem.

---

## 4. Signature and key-establishment schemes

### 4.1 ML-DSA-65

**Parameters.**

| $(k,\ell)$ | $\eta$ | $\tau$ | $\beta = \tau\eta$ | $\gamma_1$ | $\gamma_2$ | $\omega$ | $d$ |
|---|---|---|---|---|---|---|---|
| $(6,5)$ | 4 | 49 | 196 | $2^{19}$ | $(q-1)/32 = 261{,}888$ | 55 | 13 |

**Key generation.** Expand $\mathbf{A} \in R_q^{k\times\ell}$ from a seed $\rho$. Sample $\mathbf{s}_1 \in R^{\ell}$ and $\mathbf{s}_2 \in R^{k}$ with coefficients uniform on $[-\eta,\eta]$. Compute

$$\mathbf{t} = \mathbf{A}\mathbf{s}_1 + \mathbf{s}_2 = \mathbf{t}_1 \cdot 2^{d} + \mathbf{t}_0 .$$

The public key is $(\rho, \mathbf{t}_1)$. The low part $\mathbf{t}_0$ stays in the secret key.

**Signing: Fiat-Shamir with Aborts.** Let $\mu$ be the message representative. Repeat until no abort:

1. Sample $\mathbf{y} \in R^{\ell}$ with coefficients in $(-\gamma_1, \gamma_1]$.
2. $\mathbf{w} = \mathbf{A}\mathbf{y}$ and $\mathbf{w}_1 = \mathrm{HighBits}(\mathbf{w}, 2\gamma_2)$.
3. $\tilde{c} = H(\mu \,\Vert\, \mathrm{w1Encode}(\mathbf{w}_1))$ and $c = \mathrm{SampleInBall}(\tilde{c})$, a polynomial with exactly $\tau$ coefficients in $\{-1,+1\}$.
4. $\mathbf{z} = \mathbf{y} + c\,\mathbf{s}_1$ and $\mathbf{r}_0 = \mathrm{LowBits}(\mathbf{w} - c\,\mathbf{s}_2,\ 2\gamma_2)$.
5. **Abort** if $\lVert \mathbf{z} \rVert_\infty \ge \gamma_1 - \beta$ or $\lVert \mathbf{r}_0 \rVert_\infty \ge \gamma_2 - \beta$.
6. $\mathbf{h} = \mathrm{MakeHint}(-c\,\mathbf{t}_0,\ \mathbf{w} - c\,\mathbf{s}_2 + c\,\mathbf{t}_0,\ 2\gamma_2)$.
7. **Abort** if $\lVert c\,\mathbf{t}_0 \rVert_\infty \ge \gamma_2$ or $\mathbf{h}$ has more than $\omega$ ones.

The signature is $\sigma = (\tilde{c}, \mathbf{z}, \mathbf{h})$.

What each abort achieves:

- **Bound on $\mathbf{z}$.** Since $\lVert c\,\mathbf{s}_1 \rVert_\infty \le \beta$, accepting only $\lVert \mathbf{z} \rVert_\infty < \gamma_1 - \beta$ makes the distribution of $\mathbf{z}$ independent of $\mathbf{s}_1$. This is the zero-knowledge property.
- **Bound on $\mathbf{r}_0$.** Guarantees $\mathrm{HighBits}(\mathbf{w} - c\,\mathbf{s}_2) = \mathbf{w}_1$, so the verifier can reconstruct the commitment without learning $\mathbf{s}_2$.
- **Bounds on $c\,\mathbf{t}_0$ and the hint weight.** Keep the hint correct and within its fixed-size encoding.

**Verification.** Compute $c$ from $\tilde{c}$ and

$$\mathbf{w}_1' = \mathrm{UseHint}\big(\mathbf{h},\ \mathbf{A}\mathbf{z} - c\,\mathbf{t}_1 \cdot 2^{d},\ 2\gamma_2\big).$$

Accept if and only if all of the following hold:

- $\lVert \mathbf{z} \rVert_\infty < \gamma_1 - \beta$;
- $\mathbf{h}$ is well-formed with at most $\omega$ ones;
- $\tilde{c} = H(\mu \,\Vert\, \mathrm{w1Encode}(\mathbf{w}_1'))$.

The verifier recovers the high bits $\mathbf{w}_1$ only. Because it holds $\mathbf{t}_1$ and not $\mathbf{t}_0$, the quantity $\mathbf{A}\mathbf{z} - c\,\mathbf{t}_1 2^{d}$ differs from $\mathbf{w} - c\,\mathbf{s}_2$ by $c\,\mathbf{t}_0$; the hint corrects the resulting carries. Verification makes no comparison of low-order bits.

**Batching.** ML-DSA admits no algebraic batch verification across distinct public keys or messages, and none is implemented. Each signature is verified on its own.

**Signing modes in deployment.**

| Signer | Mode | FIPS 204 context string |
|---|---|---|
| Account transactions | set by the wallet; the SDK signs deterministically | empty |
| Validator votes and proposals | deterministic | empty |
| Peer transport | hedged (randomized) | suite name and role |
| Client channel endpoint | hedged | suite name and `endpoint-offer` |

Where the context string is empty, domain separation is a prefix inside the signed message (§9.2).

### 4.2 ML-KEM-768

**Parameters.** $k = 3$; $\eta_1 = \eta_2 = 2$; compression $(d_u, d_v) = (10, 4)$. Decapsulation failure probability $2^{-164.8}$.

**Construction.** An IND-CPA public-key encryption scheme, K-PKE, is built on Module-LWE with secrets and errors drawn from $\mathrm{CBD}_\eta$: each coefficient is the difference of two sums of $\eta$ uniform bits, supported on $[-\eta, \eta]$. A Fujisaki-Okamoto transform with implicit rejection turns it into an IND-CCA2 key-encapsulation mechanism.

**Use.** Ephemeral only. A fresh key pair is generated per handshake and discarded: by the responder in the peer handshake, and by the client in the client channel. No long-term KEM key exists anywhere in the system, which gives forward secrecy against later compromise of signing keys.

### 4.3 SLH-DSA-SHAKE-256s

A stateless hash-based signature: a hypertree of XMSS trees over WOTS+ one-time signatures, with FORS few-time signatures at the leaves. Its security rests only on properties of SHAKE256, a different assumption from the lattice schemes above.

**Parameters.** $n = 32$; $h = 64$; $d = 8$; $h' = 8$; $a = 14$; $k = 22$; $w = 16$. NIST category 5. Signing is randomized.

It is used only for root authority (§7), where signatures are rare and their 29,792-byte size is immaterial.

---

## 5. Security estimates

Estimates use the Core-SVP model. The best known attacks run BKZ lattice reduction with block size $b$; the cost of one shortest-vector call by sieving is taken as

$$2^{0.292\,b}\ \text{(classical)} \qquad\text{and}\qquad 2^{0.265\,b}\ \text{(quantum)}.$$

For any fixed $b$ the quantum estimate is the smaller of the two.

| Scheme | Problem | $b$ | Classical | Quantum | NIST category |
|---|---|---|---|---|---|
| ML-KEM-768 | Module-LWE | 625 | $2^{182}$ | $2^{165}$ | 3 |
| ML-DSA-65 | Module-LWE (key recovery) | 624 | $2^{182}$ | $2^{165}$ | 3 |
| ML-DSA-65 | Module-SIS (forgery) | 638 | $2^{186}$ | $2^{169}$ | 3 |
| SLH-DSA-SHAKE-256s | hash preimage / collision | n/a | $2^{256}$ / $2^{128}$ | n/a | 5 |

Notes:

- Block sizes are those reported in the CRYSTALS-Kyber and CRYSTALS-Dilithium Round-3 submissions for the corresponding parameter sets. Readers should confirm them against those documents.
- NIST category 3 means at least as hard to break as exhaustive key search on AES-192.
- Core-SVP counts one sieving call and ignores memory and polynomial factors. It is a conservative lower bound, not a concrete attack cost.
- A category-3 KEM does not confer category-3 security on a whole protocol. The transports' transcript hash, key derivation and key confirmation use SHA-256, whose collision resistance is 128 bits classically.
- Conformance to an algorithm standard is not FIPS 140 module validation. No side-channel resistance claim is made.

---

## 6. Consensus and finality

### 6.1 Engine

The engine is a fork of CometBFT v0.40.0 with every classical key type removed. The Tendermint voting state machine is upstream's. Votes and proposals are signed with ML-DSA-65 by a local file signer; there is no remote signer. The engine talks to the Rust application over a local Unix socket.

### 6.2 Finality

A block is final when it is committed with precommits from validators holding more than two thirds of voting power. Finality is immediate and absolute: committed blocks are never reorganized.

### 6.3 Timing

Launch values:

| Setting | Value |
|---|---|
| Propose timeout / increment per round | 3 s / 500 ms |
| Prevote timeout / increment | 1 s / 500 ms |
| Precommit timeout / increment | 1 s / 500 ms |
| Commit timeout | 4 s |
| Empty blocks | produced |

The **nominal block interval is 5 seconds**. It is a planning figure: the realized interval is the commit timeout plus one round's latency, and nothing enforces 5 seconds.

Protocol windows are counted in blocks. At the nominal interval:

| Window | Blocks | Duration |
|---|---|---|
| Transaction expiry lifetime (maximum) | 240 | 20 minutes |
| Unbonding margin | 720 | 1 hour |
| Epoch | 17,280 | 1 day |
| Root control validity window (maximum) | 34,560 | 2 days |
| Governance timelock | 34,560 | 2 days |
| Upgrade, handover and kit-replacement notice | 120,960 | 7 days |
| Governance deposit period; voting period | 120,960 each | 7 days each |
| Evidence age | 241,920 | 14 days |

If blocks arrive faster than nominal, every block-only window is shorter in wall-clock time. Unbonding is the exception: it also requires 1,209,600 + 3,600 seconds to have elapsed.

### 6.4 Validator set

- **At launch:** one validator, behind one sentry. No fault is tolerated; if the validator stops, the chain halts.
- **Cap:** at most 16 active validators (launch value). Governance may set the cap between 4 and 32. The code's hard bound is 64, and exceeding 32 requires a root-signed upgrade.
- **Registration is permissioned.** The registering account must be on the approved-operator list, which governance maintains, and must supply an ML-DSA-65 proof of possession of the consensus key.
- **Activation:** a registration or key rotation at height $H$ takes effect at $H + 2$.
- **Keys:** a consensus key is never reused, and a node's peer key must differ from its validator key.
- **No ranking.** The cap bounds the registered set; there is no standby set.

Self-bond requirements and reward rules are in the Tokenomics paper.

### 6.5 Evidence and penalties

| Fault | Consequence |
|---|---|
| Duplicate vote | A 5% stake penalty, and the validator is removed permanently |
| Light-client attack | Evidence is recorded; no penalty |
| Downtime | Not penalized in v1 |

The penalty takes effect at $H + 2$. Its accounting is specified in the Tokenomics paper.

### 6.6 Block limits

| Limit | Value |
|---|---|
| Block size | 1,048,576 bytes |
| Transaction size | 262,144 bytes |
| Transactions per block | 1,000 |
| Ordinary transaction bytes per block | 1,000,000 |
| Signature verifications per block | 200 |
| Engine mempool | 2,100 transactions; 16,000,000 bytes |
| Application admission queue | 2,000 entries; 10,000,000 bytes; 2,000 signature checks |

The admission queue refuses new entries when full and does not evict.

### 6.7 On-chain governance

Governance runs from the first block. Voting weight is bonded stake at the parent block, with no vote delegation. It has two action classes: bounded changes to three parameters (the fee profile, the minimum self-bond and the validator cap) and maintenance of the approved-operator list. Thresholds and deposits are in the Tokenomics paper. Every other change needs root authority.

---

## 7. Identity and root authority

### 7.1 Address derivation (`D-Addr`)

`D-Addr` is the name earlier papers gave to the account address. The account identifier is

$$\mathit{id} = \text{SHA3-256}\big(\texttt{"DYTALLIX/ACCOUNT-ORIGIN/V1\textbackslash 0"} \,\Vert\, \mathit{net} \,\Vert\, \mathrm{len}_{16}(\mathit{chain}) \,\Vert\, \mathit{chain} \,\Vert\, \mathit{alg} \,\Vert\, \mathrm{len}_{32}(\mathit{pk}) \,\Vert\, \mathit{pk}\big)$$

with `net` one byte, `alg` a 16-bit big-endian algorithm code, and lengths big-endian. The address is

```
payload = [ version = 1, kind = 1 ] ‖ id          (34 bytes)
address = Bech32m( "dytallix", payload )
```

- A mainnet address is 70 characters: an 8-character prefix, the separator, 55 data characters and a 6-character checksum.
- Canonical form is lowercase.
- The chain identifier and network code are inside the hash, so one key yields different addresses on different networks.

### 7.2 Key exposure, rotation and recovery

- **No commit-reveal.** Every signed transaction carries the full public key. An address that has only received funds has published a hash of its key; its first outgoing transaction publishes the key. This is acceptable because recovering an ML-DSA secret key from its public key is the Module-LWE problem.
- **Stable identity.** The identifier is derived once, from the origin key. It does not change on rotation.
- **Rotation.** A recovery action replaces the active key. Each key has a generation number, and a transaction must name the active key and generation.
- **Recovery.** Guardian-based recovery, with staged policy changes and delays, is native to the account model.

### 7.3 Root authority

Five key kits are held by five people, one each. Kit $N$ holds key $N$ of each role. Any three kits act.

| Role | Authorizes |
|---|---|
| Genesis | The genesis a production node will start from |
| Upgrade | State migrations, release handover, post-halt restart, kit replacement |
| Freeze | Freezing user transactions while consensus continues |
| Resume | Lifting a freeze |

**Signed message.**

```
"DYTALLIX-ROOT-AUTHORIZATION\0"
‖ version (u16)
‖ len(profile) (u16) ‖ profile
‖ len(chain)   (u16) ‖ chain
‖ len(action)  (u16) ‖ action
‖ sequence (u64) ‖ not_before (u64) ‖ not_after (u64)
‖ SHA-512(artifact)
```

All integers are big-endian. The FIPS 205 context string is `DYTALLIX/ROOT/v1/<action>`.

**Acceptance.** A control is accepted only if:

- at least three signatures verify under distinct policy keys of the correct role; signatures must be strictly ordered, which rejects duplicates;
- the chain, action and artifact digest match;
- the sequence number is exactly the next one;
- the current height is inside the validity window, which spans at most 34,560 blocks and is anchored to a finalized application hash.

Together these bind a control to one chain, one action, one artifact and one moment, so it cannot be replayed.

**Notice.** Upgrades, handovers and kit replacements take effect 120,960 blocks after admission, seven days at the nominal interval, counted in blocks only.

**Kit replacement.** Signed by three current upgrade keys together with proofs of possession from the incoming keys. It covers the upgrade, freeze and resume roles. Genesis keys are used once.

**Verification boundary.** The node verifies SLH-DSA through a separate helper process pinned by digest, one signature per call. The threshold is counted in the node.

**Limits of root authority.** It cannot move account balances. Operational keys never acquire root authority.

---

## 8. Networking

### 8.1 Peer handshake

Suite identifier: `dytallix-pqcp2p-component-v2/mlkem768/mldsa65/hkdfsha256/aes256gcm`. Let $I$ be the initiator and $R$ the responder, each with a static ML-DSA-65 identity key known to the other in advance.

| # | Direction | Message | Content |
|---|---|---|---|
| 1 | $I \to R$ | Hello | network name (length-prefixed), 32-byte nonce, both identity public keys |
| 2 | $R \to I$ | Offer | ephemeral ML-KEM-768 key $\mathit{ek}$; signature by $R$ over (suite, network, nonce, $I$, $R$, $\mathit{ek}$) |
| 3 | $I \to R$ | Response | ciphertext $\mathit{ct} = \mathrm{Encaps}(\mathit{ek})$; signature by $I$ over (Offer, Offer signature, $\mathit{ct}$) |
| 4 | $R \to I$ | ServerFinished | HMAC-SHA-256 key confirmation |
| 5 | $I \to R$ | ClientFinished | HMAC-SHA-256 key confirmation |

**Authentication is mutual.**

- $I$ verifies the Offer signature against $R$'s pinned key before encapsulating.
- $R$ verifies the Response signature against $I$'s pinned key, and rejects a Hello naming an unpinned initiator before doing any post-quantum work.
- Each signature covers both identities, the network, the nonce and the ephemeral key, under a context string naming the signer's role.

**Key establishment.**

- $I$ encapsulates to $R$'s ephemeral key. Only the ciphertext is transmitted.
- $R$ decapsulates. The shared secret $K$ never crosses the wire and is erased after derivation.

**Key schedule.**

$$\mathit{th} = \text{SHA-256}(\text{Response} \,\Vert\, \text{Response signature})$$

$$\mathit{okm} = \text{HKDF-SHA-256}\big(\mathit{ikm} = K,\ \mathit{salt} = \mathit{th},\ \mathit{info} = \text{suite} \,\Vert\, \texttt{"/traffic-and-confirmation"},\ L = 128\big)$$

The 128 bytes yield two directional AES-256 keys and two confirmation keys. Confirmation tags are compared in constant time.

**Not provided.** Identity hiding: both public keys are sent in clear in the Hello.

### 8.2 Records

- AES-256-GCM with one key per direction.
- Nonce: four zero bytes followed by a 64-bit big-endian sequence number. The receiver accepts only the exact next sequence.
- The 16-byte frame header is authenticated as associated data.
- At most 16 KiB of plaintext per record.
- No in-session rekeying. A direction fails after $2^{20}$ records and the peers reconnect.

### 8.3 Admission and denial-of-service controls

There is no peer discovery and no peer scoring. A misbehaving peer is disconnected.

| Control | Value |
|---|---|
| Peer pin | full public key, exact address and port, and a persistent-peer entry |
| Inbound filter | pinned source addresses only, checked before any post-quantum work |
| Concurrent handshakes | 8 |
| Handshake timeout | 5 s |
| Maximum peers | 64 |
| Send and receive rate | 5,120,000 bytes per second each |
| Disabled | peer exchange, seed nodes, remote signer, gRPC, profiling and metrics listeners, TLS |

Sentries and endpoints run a signer that refuses every signature.

**Residual risk.** A host at a pinned address can hold the eight handshake slots for the timeout period each.

### 8.4 Client channel

Suite identifier: `dytallix-client-channel-v1/mlkem768/mldsa65/hkdfsha256/aes256gcm`.

- The client sends an ephemeral ML-KEM-768 key. The endpoint encapsulates to it and signs the offer with its published ML-DSA-65 key.
- **The endpoint is authenticated; the client is anonymous by design.** Clients authenticate by signing transactions.
- The key schedule and record layer follow §8.1 and §8.2, with a $2^{20}$-record limit per direction.
- One request per connection. Launch limits are 16 connections in total and 2 per client address.

### 8.5 Launch topology

One validator pinned only to one sentry. The sentry carries the client channel and a plain-HTTP status page. The validator accepts no inbound connection except from its sentry. The status page is unauthenticated and nothing the chain trusts depends on it.

---

## 9. State machine and wire structures

### 9.1 Transaction families

| Family | Purpose | Authorization |
|---|---|---|
| `OrdinaryV2` | Transfers, data, dead-man's-switch, staking, validator lifecycle | Account signature |
| `OrdinaryV3` | The above, plus governance | Account signature |
| `Recovery` | Rotation, guardians, recovery policy | Recovery rules |
| `EpochObservation` | Protocol-derived utilization record; user submissions are refused | Protocol |
| `EmergencyControl`, `UpgradeControl`, `HandoverControl`, `KitReplacement` | Root controls | 3-of-5 root authority |

**Ordinary actions.**

- `Send`, `Data`
- `DmsRegister`, `DmsPing`, `DmsClaim`
- `RewardBond`, `RewardBeginUnbond`, `RewardClaim`
- `ValidatorRegister`, `ValidatorRotateKey`, `ValidatorExit`, `ValidatorWithdraw`
- `GovernanceProposal`, `GovernanceDeposit`, `GovernanceVote` (V3 only)

**Recovery actions.** `Enroll`, `Spend`, `Rotate`, `Start`, `Finalize`, `Cancel`, `Resume`, `StagePolicy`, `ActivatePolicy`, `CancelPolicy`.

No action deploys or invokes user-supplied code.

### 9.2 Signed transaction body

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

- The encoding is a custom length-prefixed binary format.
- The signature is pure ML-DSA-65 over these bytes.
- The outer transport is JSON carrying the signed envelope in base64. Root controls are decoded from the raw transaction bytes instead.

The fee fields are defined in the Tokenomics paper.

### 9.3 Acceptance and replay protection

A transaction is accepted only if:

- its network, chain identifier and genesis digest equal the chain's;
- the named key and generation are the account's active ones;
- its nonce equals the account's next nonce exactly, which then increases by one;
- the current height is below its expiry height, and the expiry is within 240 blocks.

A signature is therefore valid on one chain, for one genesis, one account state and one nonce.

### 9.4 Identifiers

| Identifier | Definition |
|---|---|
| Transaction ID | SHA3-256 of the signed body bytes |
| Envelope hash | SHA3-256 of the wire encoding |
| Engine transaction hash | SHA-256 of the raw transaction bytes |

### 9.5 State commitment

- **Tree.** A Jellyfish Merkle tree. Keys are hashed with SHA3-256, leaves are SHA3-256 of the value, and the tree version is the block height.
- **Application hash.**

$$\mathit{app\_hash} = \text{SHA-256}\big(\texttt{"dytallix-cometbft-app-v1"} \,\Vert\, \mathrm{JSON}(\mathrm{hex}(\mathit{state\_root}), \mathit{anchor})\big)$$

  At height 0 the domain string is `dytallix-cometbft-genesis-v1` and the hash covers the state root alone.

- **Proofs.** Balance and state queries return Merkle proofs against the state root, which clients check.
- **Value encodings** are mixed across key prefixes: canonical JSON, a compact binary encoding, and big-endian integers. A per-prefix table is an open specification item.

### 9.6 Determinism

All consensus arithmetic is integer arithmetic on fixed-width types. No floating-point value occurs on the consensus path. Every division is a floor division whose remainder has a defined destination.

---

## 10. Implementation status and open items

The following are open at the time of writing (*Spec §9.4, §12*):

- **No audit.** The code has not been independently audited.
- **Self-declared qualification.** The peer transport is labeled experimental in source, and the engine reports itself as not yet production-qualified.
- **No genesis.** The mainnet genesis has not been built or signed.
- **Fork delta.** The difference between the forked consensus code and upstream CometBFT v0.40.0 has not been independently reviewed.
- **Signing mode.** Whether the account-signature library's default signing call is hedged is not established.
- **Hash strength.** The transports use SHA-256 for transcript and key derivation alongside a category-3 KEM.
- **Session lifetime.** There is no rekeying; sessions end at $2^{20}$ records.
- **Encodings.** A per-prefix state encoding table and byte layouts for recovery and root-control envelopes are not yet published.

## 11. Research directions (not part of v1)

Each would require a root-signed upgrade.

- A contract runtime. One design constraint is fixed in advance: no interface may accept a private key as an input, because transaction inputs are public.
- Validator sets beyond 32, open registration, a ranked active set and downtime accountability.
- Transfer of root authority to on-chain governance.
- In-session rekeying, a stronger transcript hash, and identity hiding in the peer handshake.

## References

- NIST FIPS 203, *Module-Lattice-Based Key-Encapsulation Mechanism Standard*, August 2024.
- NIST FIPS 204, *Module-Lattice-Based Digital Signature Standard*, August 2024.
- NIST FIPS 205, *Stateless Hash-Based Digital Signature Standard*, August 2024.
- `SPECIFICATION.md` and `launch/TRUST_MODEL.md`, DytallixHQ/dytallix.
