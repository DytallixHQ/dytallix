# Dytallix Foundational Whitepaper

**Version 2.0 — Mainnet v1 Architecture (draft) · 28 November 2026 · Network: `dytallix-mainnet-1`**

## Abstract

Dytallix is a Layer 1 blockchain engineered for a world in which cryptographically relevant quantum computers exist. It is post-quantum native: consensus votes, transaction authorization and network handshakes rely on NIST-standardized post-quantum primitives, with no classical elliptic-curve cryptography anywhere in the protocol.

This foundational paper explains the project's purpose, principles and design constraints, and summarizes the mainnet v1 architecture at a systems level. Two companion papers carry the detail:

- **Technical Whitepaper v2.0**: cryptography, networking, consensus and data structures.
- **Tokenomics Whitepaper v2.0**: the two tokens, fees, issuance, rewards and governance thresholds.

## Document Status & Changelog (v1.0 → v2.0)

- **Canonical alignment.** Every architectural and economic statement is synchronized with the `dytallix-mainnet-1` codebase, `SPECIFICATION.md` and `launch/TRUST_MODEL.md`. Those sources govern where this paper differs from them.
- **Key updates in this paper.**
    - **Native execution at genesis.** General-purpose smart contracts are deferred to a later upgrade. Mainnet v1 runs a fixed set of native transactions.
    - **Consensus.** The v1.0 slot-based design is replaced by a post-quantum fork of CometBFT with immediate finality and blocks about every five seconds.
    - **Root controls and validator growth.** The paper documents the three-of-five root key structure and the roadmap to a validator set of 16, then 32.
    - **Token custody.** Genesis allocations are public accounts. The v1.0 description of contract-enforced vesting is withdrawn.
    - **Scope.** This paper now covers the protocol only.
- **Supersession.** Version 2.0 supersedes and retires the January 2026 v1.0 research drafts, which are archived unchanged in `docs/archive/v1-jan-2026/`.

---

## 1. Introduction

The near-term problem is not speculative. Adversaries can capture encrypted traffic today and decrypt it later. Any data whose confidentiality must survive beyond the quantum horizon is already at risk if it is transmitted or stored under classical public-key cryptography.

In distributed systems the threat is existential. If an attacker can derive private keys from public keys at scale, they can forge transactions, hijack validator identities and rewrite economic history.

Dytallix is built to remain secure when classical assumptions fail.

---

## 2. The Quantum Imperative

### 2.1 The cryptographic deadline

Nearly every blockchain in production rests its signatures on elliptic-curve cryptography, and nearly every secure connection rests its key exchange on the same family of problems. A sufficiently large, fault-tolerant quantum computer, a cryptographically relevant quantum computer (CRQC), solves those problems efficiently.

No such machine is publicly known to exist. The date it arrives is uncertain. What is certain is that the exposure begins before it arrives, in two distinct ways.

### 2.2 Harvest now, decrypt later

Confidentiality fails first. Encrypted traffic can be recorded today and stored indefinitely. If the key exchange that protected it was classical, the recording can be decrypted once a CRQC exists.

The attack requires no capability today beyond storage. Data that must stay secret for ten or twenty years is exposed by traffic captured now.

### 2.3 Trust now, forge later

Integrity fails next, and for a ledger it is the graver failure. A signature made today with a classical key is trusted today. Once a CRQC exists, the private key behind any published classical public key can be recovered, and with it the ability to sign as the original holder.

- **Ownership can be forged.** Whoever recovers an account's key can move its assets.
- **History can be contested.** A signed record no longer proves who signed it. Contracts, approvals, firmware releases and audit trails that depend on a classical signature lose their evidentiary value.
- **The exposure is already published.** Every account that has ever signed a transaction on a classical chain has placed its public key on a permanent public ledger. Nothing can withdraw it.

Harvest now, decrypt later threatens what was meant to stay secret. Trust now, forge later threatens what was meant to stay true. A system of record must be built to withstand both.

### 2.4 Why migration is not an answer

A chain that already holds value under classical keys cannot simply upgrade its way out.

- **Every holder must act.** Assets reach a quantum-safe address only when their owner moves them. Lost keys, dormant holders and abandoned accounts cannot migrate.
- **Published keys stay published.** Migration protects future transactions. It does nothing for keys already exposed.
- **The transition is the risk.** Hybrid periods, new address formats and contentious forks concentrate complexity at the moment security matters most.

Assets and records issued on a post-quantum native ledger are born secure. They never need a rushed cryptographic migration.

---

## 3. Foundational Principles

These are the non-negotiable principles that constrain every technical and economic decision. They define what Dytallix optimizes for and what it will not trade away.

### 3.1 Philosophical imperative

Satoshi invented Bitcoin as an exit from fiat currency debasement and centralized control: a system ruled by mathematics rather than decree. That promise remains incomplete as financial rails and digital identity are increasingly mediated by centralized checkpoints.

Quantum computing introduces a deeper threat. If the foundational mathematics fail, political debates about regulation and access become irrelevant.

Dytallix exists to answer that threat. We assert that quantum-secure, permissionless transactions are a requirement for preserving human agency in a post-quantum era. If the cryptography breaks, sovereignty and the ability to transact independently vanish.

### 3.2 Zero-Legacy Mandate

Backward compatibility is not neutral. It preserves assumptions that were made under weaker cryptographic threat models.

Dytallix adopts a zero-legacy mandate: the protocol does not accept classical ECDSA-based accounts or hybrid transitions as valid. There is no classical signature scheme, no classical key exchange and no fallback path in any release.

This avoids building permanent dependencies on compromised primitives.

### 3.3 Open-Source Imperative

A post-quantum chain cannot rely on secrecy or on trust in a centralized maintainer. Post-quantum primitives are complex and sensitive to implementation errors. The only credible security posture is public auditability.

Dytallix is open source because:

- **Auditability.** Security claims must be verifiable by independent reviewers.
- **Forkability.** Any party can reproduce and evolve the system without permission.
- **Many eyes.** Global inspection is structurally superior to black-box trust.

Releases and the genesis are reproducible. Anyone can rebuild them from source and compare the result byte for byte.

### 3.4 Standards over invention

Dytallix invents no cryptography. It uses the three post-quantum standards NIST finalized in 2024, at the parameter sets those standards define.

| Purpose | Standard | Algorithm |
|---|---|---|
| Signatures | FIPS 204 | ML-DSA-65 |
| Key establishment | FIPS 203 | ML-KEM-768 |
| Root controls | FIPS 205 | SLH-DSA-SHAKE-256s |

The root controls deliberately rest on a different mathematical family from everyday signatures. A weakness discovered in one family does not reach the keys that govern upgrades.

---

## 4. Design Goals and Non-Goals

### 4.1 Goals

- Post-quantum native security across consensus, networking and transactions.
- Practical throughput despite kilobyte-class signatures.
- Economic spam resistance tuned for post-quantum bandwidth costs.
- Deterministic execution, with every node computing identical results in integer arithmetic.
- Controlled upgrades when new attacks or standards emerge.
- Operational simplicity for validators and developers.

### 4.2 Non-goals of mainnet v1

- Compatibility with legacy elliptic-curve wallets or signing systems.
- A general-purpose smart contract engine at genesis. It is a later upgrade.
- Cross-chain bridges.
- Privacy by default at every layer. The baseline is quantum-secure authenticity and transport confidentiality.

Keeping the first release small is a security decision. A protocol that can be read in full can be reviewed in full.

---

## 5. Competitive Landscape

The market has produced four responses to the quantum threat.

| Approach | How it works | Consequence |
|---|---|---|
| **Classical chains with a migration plan** | Keep elliptic-curve signatures now and add post-quantum options by later upgrade. | The largest ecosystems. Every holder must migrate, and keys already published stay exposed. |
| **Hybrid schemes** | Require a classical and a post-quantum signature together. | Larger transactions and two systems to keep correct. The classical dependency remains in the protocol. |
| **Hash-based native chains** | Use hash-based signatures from genesis. | Conservative assumptions. Some designs require wallets to track signature state, where an error can expose a key. |
| **Standards-based post-quantum native chains** | Use the NIST-standardized schemes from genesis, with no classical path. | No migration and no legacy exposure, at the cost of larger keys and signatures. |

Dytallix is in the last category, by design. Its advantage is architectural purity: an address format, a transport and a consensus engine built for post-quantum keys from the first block, with nothing retrofitted and nothing to remove later.

---

## 6. Mainnet v1 at a Glance

The Technical and Tokenomics papers specify each of these. This section summarizes them.

### 6.1 Accounts

An address begins `dytallix1` and is derived from the account's first public key and the network's identity. It remains the same when the owner rotates to a new key. Key rotation and guardian-based recovery are native to the account model.

### 6.2 Transactions

Mainnet v1 executes a fixed set of native actions: transferring tokens, anchoring data, staking, claiming rewards, operating validators, governance, account recovery and inheritance-style transfers. Every transaction is authorized by an ML-DSA-65 signature bound to one chain, one account and one sequence number.

### 6.3 Consensus and finality

Validators propose and vote on blocks using a fork of CometBFT in which all classical cryptography has been replaced. A block is final the moment validators holding more than two thirds of voting power commit it. There are no reorganizations. Blocks arrive about every five seconds.

### 6.4 Networking

Nodes connect only to configured peers, and both sides of every connection prove their identity before data flows. Wallets reach the network through an encrypted channel in which the node proves its identity.

### 6.5 Two tokens

- **DGT** is the stake and governance token. One billion exist from genesis. None are created or destroyed afterward.
- **DRT** is the fee and reward token. It is issued every block, and every fee paid is burned.

Separating the two keeps the cost of using the network independent of the weight of governing it.

### 6.6 Governance and root controls

- **On-chain governance.** Holders of staked DGT vote on a defined set of protocol parameters and on which operators may run validators.
- **Root controls.** Software upgrades and emergency actions require signatures from three of five independent key holders, and upgrades are public on the chain for about seven days before they take effect.

---

## 7. Business Case and Use Cases

Dytallix is not built for the speculative economy of next quarter. It is built for the durability economy of the next century: industries where data longevity exceeds the timeline to quantum viability.

For these domains, remaining on legacy cryptography is not a risk. It is a guarantee of future failure.

### 7.1 Why this matters economically

- **Hard deadline.** Harvest now, decrypt later creates present-day exposure for long-horizon confidentiality.
- **Existential integrity risk.** Once classical signatures can be forged, ownership and authorization fail.
- **Institutional migration risk.** Retrofitting legacy systems under crisis conditions creates operational loss events.

### 7.2 Illustrative use cases

**Pharmaceuticals**

- *Problem.* Drug development cycles span ten to fifteen years, followed by decades of patent and commercial value.
- *Failure mode.* Records signed or encrypted under classical keys can be captured today and broken later.
- *Dytallix.* Post-quantum signatures and an immutable ledger give integrity, provenance and priority proofs that hold over long horizons.

**Critical infrastructure: water, power, transport**

- *Problem.* Firmware updates and command channels rely on digital signatures, and equipment stays in service for decades.
- *Failure mode.* Forged signatures allow command injection, malicious updates and safety failures.
- *Dytallix.* Authorizations made under ML-DSA remain verifiable for the life of the equipment.

**Sovereign wealth and pension funds**

- *Problem.* Funds operate on thirty to fifty year horizons and hold assets whose integrity must outlast the quantum transition.
- *Failure mode.* Emergency migrations during a cryptographic crisis cause custody failures and irreversible loss.
- *Dytallix.* Ownership recorded on a post-quantum native ledger remains cryptographically valid across decades.

---

## 8. Regulatory Positioning

Navigating global regulation is a strategic pillar. Dytallix is designed so that institutional adoption does not require permissioning the base layer. Compliance attaches at custody, issuance and application boundaries, not at the consensus boundary.

### 8.1 Asset roles

- **DGT** is a governance and staking-weight token. It grants voting rights and staking capability and carries no claim on revenue, dividends or ownership of any entity.
- **DRT** is a consumable resource and operational reward. Its elastic supply and fee burn support its function as the utility that powers network execution and security.

### 8.2 Institutional posture

- **Standards alignment.** Protocol defaults are the NIST-standardized post-quantum primitives of FIPS 203, 204 and 205. Government guidance in the United States and elsewhere directs a transition to these algorithms over the coming decade.
- **Auditability.** Open-source code, reproducible builds and a public specification that cites its source for every parameter.
- **Compliance at the edge.** Regulated workflows are implemented at custody and application boundaries, without changing base-layer validation.

Use of a standardized algorithm is distinct from validation of a cryptographic module under FIPS 140, which Dytallix does not claim.

---

## 9. Roadmap: Progressive Decentralization

Dytallix widens in public, verifiable steps. Each step in the first three phases uses a mechanism that exists in mainnet v1. The launch configuration itself is set out in the launch trust model, published in the repository.

### 9.1 Phase 1: Genesis

- One canonical genesis, built reproducibly from published inputs and authorized by three of five root key holders.
- Post-quantum signatures, transport and root controls active from the first block.
- A public review of the frozen release candidate, with a bug bounty paid in DGT.
- An independent third-party security audit is planned.

### 9.2 Phase 2: Validator expansion

- Approved operators register validators on-chain, each proving possession of its post-quantum consensus key.
- The active set grows to 16 validators.
- Governance can raise the limit to 32.

### 9.3 Phase 3: Distribution and governance

- DGT moves from its genesis allocations to participants through public on-chain transfers.
- As stake distributes, on-chain governance over protocol parameters and the validator registry distributes with it.
- Root key seats are replaced or handed on by a three-of-five control, public on the chain for about seven days before it takes effect.

### 9.4 Phase 4: Protocol evolution

These require a software upgrade authorized by the root key holders, with public notice. None is part of mainnet v1.

- Validator sets beyond 32.
- A smart contract runtime.
- Transfer of upgrade authority from the root key holders to on-chain governance.

What does not change across any phase is the cryptography. The protocol is post-quantum native with one validator or with many.

---

## 10. Funding Strategy

Dytallix operates with a disciplined capital strategy that prioritizes sovereign sustainability over speculative dilution.

### 10.1 Self-funding and financial independence

Dytallix is currently self-funded through founder contributions. This is intentional:

- **Operational autonomy.** It removes short-term capital pressures and allows prioritizing cryptographic correctness and long-horizon security over rapid expansion.
- **Runway durability.** Development is funded to reach mainnet maturity without being forced into premature compromises.

### 10.2 External capital policy

Private or venture funding is considered only when operational scaling, market expansion or specific business requirements justify outside capital.

Capital is treated as an instrument, not a dependency.

### 10.3 Protocol economics

Base protocol economics are defined in the Tokenomics paper: DRT issuance funds network security through validator and staker rewards, and transaction fees are burned.

---

## 11. Risk and Security Posture

- **Implementation risk.** Mitigated by standardized primitives, open-source auditability and reproducible builds. An independent third-party audit is planned and has not yet been performed.
- **Standards maturity.** The NIST post-quantum standards are recent. Root controls rest on a separate, hash-based family so that no single assumption governs the whole system.
- **Operational risk.** A minimal launch footprint is mitigated by daily encrypted backups at a second provider and a published recovery process.
- **Economic risk.** DRT has no supply cap. The Tokenomics paper sets out issuance, burn and their boundary conditions.

---

## 12. Further Reading

- **Technical Whitepaper v2.0**: every mechanism summarized in Section 6.
- **Tokenomics Whitepaper v2.0**: supply, fees, issuance, rewards and governance.
- **`SPECIFICATION.md`**: the protocol specification, with a source reference for every parameter.
- **`launch/TRUST_MODEL.md`**: the launch trust model.

## Legal Disclaimer

This document is informational. It is not an offer or solicitation to buy or sell any asset, and it is not investment, legal or tax advice.
