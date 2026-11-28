# Dytallix Foundational Whitepaper

**Version 2.0 — Mainnet v1 Architecture (draft) · 28 November 2026 · Network: `dytallix-mainnet-1`**

## Abstract

This paper explains why Dytallix exists, what it is at launch, and what a user is trusting. It contains no mathematics. The mechanisms are specified in two companion papers:

- **Technical Whitepaper v2.0**: cryptography, networking, consensus and data structures.
- **Tokenomics Whitepaper v2.0**: the two tokens, fees, issuance, rewards and economic risks.

All three papers are derived from the protocol specification (`SPECIFICATION.md`) and the launch trust model (`launch/TRUST_MODEL.md`) in the public repository. Where a paper and those sources disagree, the sources are right.

**Status.** Mainnet has not launched. The code has not been independently audited. Version 2.0 replaces the January 2026 v1.0 papers, which described an earlier design.

## Document Status & Changelog (v1.0 → v2.0)

- **Canonical alignment.** Every architectural, mathematical and economic claim is synchronized with the `dytallix-mainnet-1` codebase, `SPECIFICATION.md` and `launch/TRUST_MODEL.md`. Those sources govern where this paper differs from them.
- **Key updates in this paper.**
    - **Native execution at genesis.** General-purpose smart contracts are deferred to after v1. Mainnet v1 runs a fixed set of native transactions.
    - **Consensus.** The v1.0 slot-based design is replaced by a fork of CometBFT with immediate finality and blocks about every five seconds.
    - **Launch trust model.** The paper now states the launch as it is: one founder-run validator, a validator limit of 16 that governance can raise to 32, and root controls held as five key kits of which any three act.
    - **Token custody.** Genesis allocations are public accounts held by the founder. The v1.0 description of contract-enforced vesting is withdrawn.
    - **Products.** The enterprise tooling is QuantumSentinel, QuantumLink and QuantumVault, each described at its actual stage.
    - **Removed.** Cross-chain bridging and the other mechanisms that v1.0 described and that were never built.
- **Supersession.** Version 2.0 supersedes and retires the January 2026 v1.0 research drafts, which are archived unchanged in `docs/archive/v1-jan-2026/`.

---

## 1. Summary

Dytallix is a proof-of-stake blockchain in which every public-key operation uses post-quantum cryptography standardized by NIST. There is no classical signature scheme, no classical key exchange and no hybrid fallback anywhere in a release binary.

What that means in practice:

- **Accounts, transactions and validator votes** are signed with ML-DSA-65.
- **Connections between nodes, and between wallets and nodes,** are protected with ML-KEM-768.
- **The controls that can upgrade or freeze the chain** are signed with SLH-DSA, and need three of five independent key holders.
- **Blocks are final when committed.** There are no reorganizations.
- **Version 1 runs a fixed set of native transactions.** It has no smart contract engine.

What it does not mean:

- It is not decentralized at launch. One validator, run by the founder, produces every block.
- It is not audited. An outside audit is planned and has not been engaged.
- It is not a claim that the software is free of defects.

Section 7 sets out the launch trust model in full. We ask readers to weigh it before anything else in this paper.

---

## 2. The problem

### 2.1 Mathematical sovereignty

Bitcoin's founding idea was that ownership could rest on mathematics instead of on an institution. A holder proves ownership with a digital signature, and no bank, court or administrator is needed to honor it. Every public blockchain since has inherited that idea.

The idea is only as strong as the mathematics. Almost every chain in production rests its signatures on elliptic-curve cryptography, whose security depends on one problem being hard for every computer that will ever exist.

### 2.2 The quantum threat

That assumption has a known expiry condition. A sufficiently large, fault-tolerant quantum computer, usually called a cryptographically relevant quantum computer (CRQC), can solve the problems behind elliptic-curve and RSA cryptography efficiently. No such machine is publicly known to exist today. Nobody can state with confidence when one will.

For a blockchain the consequence is direct. An attacker with a CRQC can derive a private key from a public key, and then sign as the owner. Sovereignty by mathematics becomes sovereignty for whoever owns the machine.

### 2.3 Harvest now, decrypt later

Confidentiality fails earlier than signatures do. Encrypted traffic can be recorded today and stored. If the key exchange that protected it was classical, the recording can be decrypted once a CRQC exists. Data that must stay secret for ten or twenty years is therefore exposed now, by traffic captured now.

### 2.4 Why migration is hard for existing chains

A chain that already holds value under classical keys faces three problems a new chain does not:

- **Published keys stay published.** Any account that has ever signed has revealed its public key permanently.
- **Every holder must act.** Funds move to a quantum-safe address only when the owner moves them. Lost keys, dormant holders and abandoned accounts cannot migrate.
- **The transition is itself a risk.** Hybrid periods, new address formats and protocol forks add complexity at the moment security matters most.

---

## 3. Design principles

### 3.1 The Zero-Legacy Mandate

Dytallix starts from one fresh genesis with no classical public-key cryptography to migrate away from.

- No account has ever held a classical key.
- No connection has ever been negotiated with a classical key exchange.
- No release binary contains classical public-key code. The build pipeline rejects it.

Symmetric encryption and hash functions remain in use. They are not broken by the known quantum algorithms in the way public-key schemes are, and the parameters chosen keep a wide margin.

### 3.2 Standards, not inventions

Dytallix uses the three post-quantum standards NIST finalized in August 2024, and invents no cryptography of its own:

| Purpose | Standard | Algorithm |
|---|---|---|
| Signatures | FIPS 204 | ML-DSA-65 |
| Key establishment | FIPS 203 | ML-KEM-768 |
| Root controls | FIPS 205 | SLH-DSA-SHAKE-256s |

The root controls deliberately use a different mathematical family from everyday signatures. If a weakness were found in lattice-based schemes, the keys that can upgrade the chain would not share it.

### 3.3 Less surface at launch

Version 1 has no smart contract engine, no cross-chain bridge, no external price feed and no peer discovery. Each of these is a well-known source of loss on other networks. Leaving them out is a decision to launch something small enough to review.

### 3.4 The open-source imperative

Security claims that cannot be checked are marketing. The node, the SDK, the genesis builder and the launch records are public under the MIT and Apache 2.0 licenses. Releases and the genesis are reproducible: anyone can rebuild them from source and compare the result byte for byte.

### 3.5 Disclosure over reassurance

The launch trust model states plainly who runs the network, who holds its controls and who holds its tokens. This paper repeats those facts without softening them. A reader should be able to decide not to rely on Dytallix on the strength of our own documents.

---

## 4. What Dytallix is at launch

This section summarizes the Technical and Tokenomics papers in plain language.

### 4.1 Accounts

An account is identified by an address beginning `dytallix1`. The address is derived from the account's first public key and from the network's identity, so the same key gives a different address on any other network. The address stays the same if the owner later rotates to a new key. Recovery arrangements with guardians are built in.

### 4.2 Transactions

Version 1 supports a fixed list of actions: sending tokens, anchoring data, staking and unstaking, claiming rewards, registering and retiring validators, governance proposals and votes, account recovery, and a dead-man's-switch for inheritance-style transfers. No transaction can deploy or run user-written code.

### 4.3 Consensus and finality

Validators take turns proposing blocks and vote on them. A block is final as soon as validators holding more than two thirds of the voting power commit it. Blocks arrive about every five seconds. The engine is a fork of CometBFT, a widely used consensus implementation, with its classical cryptography removed and replaced.

### 4.4 Networking

Nodes connect only to peers whose full public keys and network addresses they have been configured with in advance. Both sides of every connection prove their identity before any data flows. Wallets reach the network through an encrypted channel in which the node proves its identity and the wallet stays anonymous.

### 4.5 Two tokens

- **DGT** is the stake and governance token. One billion exist from genesis. None are ever created or destroyed afterward.
- **DRT** is the fee and reward token. It is issued every block and every fee paid is destroyed.

The Tokenomics paper gives the detail, including who holds DGT at genesis.

### 4.6 Governance and root controls

Two mechanisms can change the network, and they have different reach:

- **On-chain governance** lets holders of staked DGT vote on a narrow set of parameters and on which operators may run validators.
- **Root controls** cover everything else: software upgrades, emergency freezes of user transactions, and resuming after a freeze. Five people each hold one key kit, and any three must sign. Upgrades are public on the chain for about seven days before they take effect.

---

## 5. Who this is for

Dytallix is aimed at records and value that must remain trustworthy for longer than classical cryptography can be relied on. The examples below describe where the design fits. They are not statements about customers or deployments.

### 5.1 Pharmaceuticals and life sciences

Trial data, batch records and regulatory submissions are retained for decades, and their integrity is the point of keeping them. A timestamped fingerprint of a record, signed with a post-quantum key and anchored on a ledger, lets an inspector confirm years later that the record is unchanged, without the record itself ever leaving the organization.

### 5.2 Critical infrastructure

Control systems in energy, water and transport stay in service for twenty to forty years. Firmware signatures and configuration approvals made today need to remain verifiable for that whole period. A signature scheme expected to weaken within the equipment's life is a planned vulnerability.

### 5.3 Sovereign and long-horizon capital

A sovereign fund, an endowment or a pension plans in generations. For such a holder, the question is not whether an asset's cryptography is safe this year but whether it will be when the asset is next moved. Custody designed around post-quantum keys from the first day removes a forced migration from the future.

### 5.4 Honest limits

At launch Dytallix has one validator and no audit. It is suitable for evaluation, integration work and low-value use. Organizations with the requirements above should treat version 1 as a system to assess, and should read Section 7 before relying on it for anything of consequence.

---

## 6. Landscape and regulation

### 6.1 Approaches in the market

We describe categories instead of ranking competitors. Other projects change quickly, and readers should check each one's current documentation.

| Approach | How it works | Trade-off |
|---|---|---|
| **Classical chains with a migration plan** | Keep elliptic-curve signatures now; add post-quantum options later by protocol upgrade. | Largest ecosystems and liquidity. Migration depends on every holder acting, and published keys remain exposed. |
| **Hybrid schemes** | Require both a classical and a post-quantum signature. | Protects against an undiscovered flaw in the newer scheme. Larger transactions, more code, and two systems to keep correct. |
| **Hash-based native chains** | Use hash-based signatures from genesis. | Very conservative security assumptions. Some variants require wallets to track signature state, where a mistake can expose a key. |
| **Standards-based post-quantum native chains** | Use the NIST-standardized schemes from genesis, with no classical path. | No migration and no legacy exposure. Newer standards with a shorter track record, and larger keys and signatures than classical schemes. |

Dytallix is in the last category. Its costs are real: a signature is a little over three kilobytes, against well under a hundred bytes for elliptic-curve schemes, which limits how many transactions fit in a block.

### 6.2 Regulatory direction

Governments have set dates. Public guidance from the United States directs agencies and suppliers to move to post-quantum algorithms over the coming decade, with classical public-key algorithms scheduled to be phased out of approved use in the first half of the 2030s. Comparable guidance exists in the European Union, the United Kingdom and elsewhere. Readers should consult the current text of the guidance that applies to them.

Dytallix aligns with that direction by using the standardized algorithms at the parameter sets the standards define.

Two limits apply:

- **Using a standardized algorithm is not the same as a validated module.** Dytallix's cryptographic libraries have not been through FIPS 140 validation, and we make no claim that they have.
- **Nothing here is legal or compliance advice.** Whether Dytallix satisfies a specific obligation is for the organization and its advisers to determine.

---

## 7. What you are trusting at launch

This section restates the launch trust model. That document governs if the two differ.

| Area | At launch | What it does not protect against |
|---|---|---|
| **Validators** | One validator, run by the founder, behind one relay server that also serves wallets. | There is no fault tolerance. If the validator stops, the chain pauses until it is restored. The founder alone decides what enters blocks. |
| **Root controls** | Five people, the founder and four others, each hold one key kit. Any three can act. | Three holders acting together, or coerced together, can upgrade or freeze the chain. The holders are not named publicly. |
| **Tokens** | The founder holds 99.99% of DGT, in one public account per allocation bucket plus a treasury account. | Every transfer out of a bucket is visible. Nothing prevents the founder from making one. The key holders control the chain, not these accounts. |
| **Governance** | Voting weight is staked DGT. | Because the founder holds almost all DGT, the founder can decide any vote until tokens are distributed. |
| **Review** | Layers of AI-assisted assessment, labeled as such, then a 30-day code freeze with a public bug review and a bounty paid in DGT. The founder signs off against a written checklist. | The code has not been independently audited by an outside firm. A third-party audit is planned; no engagement is on record. Review reduces the risk of defects and does not prove their absence. |
| **Operations** | The founder, on a best-effort basis, with automated alerting and one backup contact. Targets are a block in 99.5% of minutes and a working endpoint in 99.0% of minutes each month. | These are goals. Expect pauses, particularly overnight in the founder's time zone. |
| **Hosting** | Two cloud servers at one provider, in different countries, with daily encrypted backups at a second provider. | A provider-wide outage or account suspension halts the chain and could lose blocks committed since the last backup. |

What does not depend on the size of the launch:

- The cryptography is the same as it would be with a hundred validators.
- The builds and the genesis are reproducible by anyone.
- The network's configuration is published.

---

## 8. Progressive decentralization

Each step below uses a mechanism that exists in version 1. None has a committed date, and each is published when it happens.

| Step | What changes | Who decides |
|---|---|---|
| **More validators** | Approved operators register on-chain, up to 16 active validators. | On-chain governance |
| **A larger set** | The limit is raised, up to 32. | On-chain governance |
| **Beyond 32** | Requires a software upgrade. | Root key holders, three of five |
| **Root key succession** | A lost kit is replaced, or a seat passes to a new holder, with about seven days' public notice. | Root key holders, three of five |
| **Token distribution** | Sales, grants and team allocations leave their bucket accounts as public transfers. | The founder |
| **Outside review** | Findings from the public review are fixed or answered on the record. A third-party audit is planned. | The founder |

Decentralization of the validator set and distribution of the token are linked. Until DGT is widely held, on-chain governance remains under the founder's control regardless of how many validators run.

Longer-term work, including a contract engine and the handover of root controls to on-chain governance, is described as research in the companion papers and is not part of version 1.

---

## 9. Capital discipline

Dytallix is self-funded by its founder and has been built without outside investment to date. That shows in the launch profile, and we consider it better to say so than to obscure it:

- Two small cloud servers, sized by measurement.
- Monitoring on free service tiers.
- One operator.
- No outside audit yet funded.

The discipline has a benefit and a cost. The benefit is that no investor timetable has pushed features into the launch that were not ready, which is why version 1 is small. The cost is everything in Section 7.

The public-sale and private-sale allocations described in the Tokenomics paper are held in founder accounts at genesis. This paper is not an offer to sell tokens and describes no sale.

---

## 10. The product suite

Three products sit alongside the chain. They run off-chain, they are at different stages, and none is required to use the network.

| Product | What it does | Status |
|---|---|---|
| **QuantumSentinel** | Scans websites, code repositories and files for quantum-vulnerable cryptography, produces an evidence-backed cryptographic bill of materials, and prioritizes what to migrate first. Available as a hosted scan and as an open-source local application. | Alpha |
| **QuantumLink** | Connects devices through an encrypted mesh, directly where possible and through a relay otherwise, using post-quantum session establishment and verifiable device identity. Traffic never touches the blockchain. | In development; pilots only |
| **QuantumVault** | Encrypts files on the user's device, protects the file keys with post-quantum key encapsulation, and issues a signed record that lets anyone confirm a file is unchanged. The deployment chooses who holds the keys. | Demo and early access |

For developers, the **Dytallix SDK** and the `dytallix` command-line wallet provide key creation, an encrypted keystore, transaction signing and balance checks verified against the chain's state.

QuantumSentinel is the natural first step for most organizations: it shows where classical cryptography is in use before any decision about what to do with it.

---

## 11. Risks

- **Centralization.** One validator and a concentrated token holding. See Section 7.
- **Unaudited code.** Defects may exist that the reviews to date have not found.
- **Young standards.** The NIST post-quantum standards were finalized in 2024. They have had years of public analysis, and far fewer than the schemes they replace.
- **Implementation risk.** A sound algorithm can be implemented unsafely. No claim of side-channel resistance is made.
- **Operational risk.** A single operator and a single hosting provider.
- **Economic risk.** DRT has no supply cap, and DGT is concentrated. See the Tokenomics paper.
- **Regulatory risk.** The treatment of digital assets varies by jurisdiction and changes.

---

## 12. Further reading

- **Technical Whitepaper v2.0**: every mechanism summarized in Section 4.
- **Tokenomics Whitepaper v2.0**: supply, fees, issuance, rewards and governance.
- **`SPECIFICATION.md`**: the protocol specification, with a source reference for every parameter.
- **`launch/TRUST_MODEL.md`**: the launch trust model.

*This document is informational. It is not an offer or solicitation to buy or sell any asset, and it is not investment, legal or tax advice.*
