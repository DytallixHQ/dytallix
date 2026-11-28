# Dytallix Tokenomics Whitepaper

**Version 2.0 — Mainnet v1 Architecture (draft) · 28 November 2026 · Network: `dytallix-mainnet-1`**

## Abstract

This paper specifies the economics of Dytallix mainnet v1: the two tokens, the genesis distribution and who holds it, fees, issuance, rewards, penalties, governance thresholds and the risks that follow. It is derived from `SPECIFICATION.md` and `launch/TRUST_MODEL.md`; references of the form *Spec §n* point to the specification, which cites the source file for every parameter. Where this paper and those sources disagree, the sources are right.

Companion papers:

- **Foundational Whitepaper v2.0**: motivation, trust model and roadmap.
- **Technical Whitepaper v2.0**: all cryptographic definitions, consensus rules and wire formats. This paper defines none of them.

**Status.** Mainnet has not launched and no genesis has been built. Parameters marked *launch value* are approved genesis inputs that bind once the genesis is built and signed. The code has not been independently audited.

*This document is informational. It is not an offer or solicitation to buy or sell any asset, and it is not investment, legal or tax advice.*

## Document Status & Changelog (v1.0 → v2.0)

- **Canonical alignment.** Every architectural, mathematical and economic claim is synchronized with the `dytallix-mainnet-1` codebase, `SPECIFICATION.md` and `launch/TRUST_MODEL.md`. Those sources govern where this paper differs from them.
- **Key updates in this paper.**
    - **Integer arithmetic only.** Every formula is stated in deterministic integer arithmetic on base units, matching the implementation.
    - **Fees.** One governed gas price and a minimum gas amount replace dimensional gas. All fees are burned; none are paid to validators.
    - **Issuance.** A proportional controller, 1,000 DRT per block falling to 500 as blocks fill, replaces the v1.0 controller that rose with load.
    - **Rewards.** Per-owner unpaid balances with a single claim; there is no staking index and no validator commission.
    - **Penalties.** A 5% deduction and permanent removal for a first duplicate vote. There is no downtime penalty.
    - **Custody.** Genesis buckets are disclosed as founder-held public accounts, with no contract-enforced vesting.
    - **Governance.** Stake-weighted voting with fixed thresholds, limited to three parameters and the approved-operator list.
    - **Roadmap separated.** Anything not built in v1 is confined to the final section.
- **Supersession.** Version 2.0 supersedes and retires the January 2026 v1.0 research drafts, which are archived unchanged in `docs/archive/v1-jan-2026/`.

---

## 1. Summary

| | DGT | DRT |
|---|---|---|
| Role | Stake, governance weight, validator self-bond | Fees and rewards |
| Supply | Fixed at 1,000,000,000 | No cap |
| Created after genesis | Never | Every block |
| Destroyed | Never | 100% of every fee |
| Held at genesis | 99.99% by the founder | 1,000,000 in named accounts |

Key facts:

- **Fees are paid in DRT and burned in full.** Validators receive no share of fees.
- **Rewards come only from new DRT issuance**, split 40% to validators, 30% to stakers and 30% to a treasury pool.
- **Issuance is 1,000 DRT per block at or below 50% block utilization, falling linearly to 500 at full blocks.**
- **A double-signing validator loses 5% of all stake bonded to it and is removed permanently.**
- **At launch one person holds almost all DGT and runs the only validator.** Section 9 states what follows from that.

---

## 2. Conventions

### 2.1 Units

| Token | Base unit | Base units per token |
|---|---|---|
| DGT | `udgt` | 1,000,000 |
| DRT | `udrt` | 1,000,000 |

Both tokens have six decimal places. Every formula below is stated in base units.

### 2.2 Arithmetic

All consensus arithmetic is integer arithmetic. No floating-point value occurs on the consensus path (*Spec §7.6*).

- Balances are unsigned 128-bit integers.
- $\lfloor x / y \rfloor$ is integer division rounding down. $x \bmod y$ is its remainder.
- $\operatorname{trunc}(x / y)$ is signed integer division rounding toward zero.
- Every remainder has a named destination, so no base unit is created or lost by rounding.

### 2.3 Time

Protocol periods are counted in blocks. The nominal block interval is 5 seconds; nothing enforces it (*Technical Whitepaper §6.3*).

| Period | Blocks | At 5 s per block |
|---|---|---|
| Epoch | 17,280 | 1 day |
| Governance timelock | 34,560 | 2 days |
| Governance deposit period; voting period | 120,960 each | 7 days each |
| Evidence age | 241,920 | 14 days |
| Unbonding margin | 720 | 1 hour |

There are 7 epochs in a week and 365 in a 365-day year.

---

## 3. DGT

### 3.1 Supply

$$S_{\mathrm{DGT}} = 1{,}000{,}000{,}000{,}000{,}000\ \texttt{udgt} = 1{,}000{,}000{,}000\ \mathrm{DGT}$$

All of it is issued at genesis. No transaction mints DGT and none burns it. The genesis builder refuses a genesis whose balances do not sum to exactly this figure.

### 3.2 Genesis allocation

| Bucket | Share | DGT | Held at genesis by |
|---|---|---|---|
| Ecosystem growth | 30% | 300,000,000 | Founder, one public account |
| Team and advisors | 20% | 200,000,000 | See below |
| — founder account | | 199,900,000 | Founder, one public account |
| — root key holders | | 100,000 | Five holders, 20,000 each |
| Public sale | 15% | 150,000,000 | Founder, one public account |
| Private sale | 15% | 150,000,000 | Founder, one public account |
| Reserve | 20% | 200,000,000 | Founder, one public account |
| **Total** | **100%** | **1,000,000,000** | |

The validator's self-bond and the bug bounty are paid out of these buckets after genesis.

### 3.3 Custody disclosures

These follow the launch trust model and are stated without qualification:

- **The founder holds 99.99% of DGT at genesis.** The remaining 0.01%, 100,000 DGT, goes to the five root key holders.
- **There are no vesting contracts.** Mainnet v1 has no contract runtime, so no allocation is locked by one. Each bucket is an ordinary account.
- **Nothing in the protocol stops the founder moving a bucket.** Every such movement is a public on-chain transfer.
- **Root key holders do not control the buckets.** Their keys can upgrade or freeze the chain. They cannot move balances.
- **The percentages are not enforced by code.** The protocol enforces the total only. The split is an approved input to the genesis build, and anyone can verify it once the genesis is published.
- **Bucket names describe intent, not constraint.** A "public sale" bucket is an account the founder controls until tokens are transferred out of it. This paper describes no sale.

The launch record states that there is no vesting at launch. The genesis builder can nevertheless apply a native time lock (a cliff followed by linear release) to a genesis balance, and rehearsal builds have used it for the team bucket. The record and the code have not been reconciled (*Spec §12*).

### 3.4 What DGT does

- **Staking.** DGT bonded to an active validator earns a share of DRT issuance (§6).
- **Validator self-bond.** A validator must keep at least 100,000 DGT self-bonded (launch value; governable between 10,000 and 1,000,000 DGT). Falling below it removes the validator.
- **Governance.** Bonded DGT is voting weight (§8). Liquid DGT carries no vote.

---

## 4. DRT

### 4.1 Supply identity

$$S_{\mathrm{DRT}}(h) = B + \sum_{i \le h} E_i - \sum_{i \le h} F_i$$

where $B$ is the genesis bootstrap, $E_i$ the DRT issued in block $i$ and $F_i$ the fees burned in block $i$.

- **Bootstrap.** $B = 1{,}000{,}000$ DRT in named genesis accounts (launch value). It exists so that the first transactions can pay fees.
- **No cap.** Nothing bounds $S_{\mathrm{DRT}}$ from above.

### 4.2 What DRT does

- Pays every transaction fee.
- Pays the account-creation fee.
- Is the unit of all validator and staker rewards.

---

## 5. Fees

### 5.1 Formula

Let $g$ be the gas a transaction consumed, $g_{\min}$ the minimum gas and $p$ the gas price in `udrt` per gas unit.

$$\mathit{fee} = \max(g,\ g_{\min}) \times p$$

There is no division, so there is no rounding.

| Parameter | Launch value |
|---|---|
| $p$ (gas price) | 10 `udrt` per gas |
| $g_{\min}$ (minimum gas) | 100,000 |
| Fee floor, $g_{\min} \times p$ | 1,000,000 `udrt` = 1 DRT |
| Account-creation fee | 10 DRT |

### 5.2 Rules

- **Failed transactions pay.** A transaction that fails or runs out of gas is charged the same way.
- **The signer caps the fee.** A transaction states a gas limit $g_{\max}$ and a maximum fee $f_{\max}$, and is valid only if $g_{\max} \times p \le f_{\max}$ and $f_{\max}$ is within the protocol's cap.
- **Gas is metered, not declared.** It is the sum of fixed overhead, bytes on the wire, bytes read and written, a per-action cost, signature verification and the receipt.
- **No tips and no priority.** A higher fee does not buy earlier inclusion.
- **No fee market.** The gas price is a governed constant, not a function of demand.

### 5.3 Burn

$$\mathit{burn} = 100\% \times \mathit{fee}$$

The fee is debited from the payer during execution and held. At the end of the block the whole held amount is added to the burned total. No part goes to a validator, a proposer or the treasury.

The account-creation fee and recovery fees follow the same path.

### 5.4 Governance bounds

Governance may change the fee profile only within bounds fixed at genesis, which keep the fee for a reference basic transfer between 0.1 and 10 DRT. The account-creation fee is bounded between 1 and 100 DRT.

---

## 6. Issuance and rewards

### 6.1 Utilization

For an epoch of $n = 17{,}280$ blocks with $b$ transaction bytes committed and a maximum of $M$ bytes per block:

$$u = \min\!\left(\left\lfloor \frac{b \times 10^{6}}{n \times M} \right\rfloor,\ 10^{6}\right)$$

$u$ is in parts per million. Every validator derives it from committed blocks. There is no external data source.

### 6.2 Emission controller

With scale $\sigma = 10^{6}$, target $u^{*}$, base $e_0$, gain $P$ and bounds $e_{\min} \le e_{\max}$, the emission for the next epoch is

$$e = \operatorname{clamp}\!\Big(e_0 + \operatorname{trunc}\!\big(P \times (u^{*} - u) / \sigma\big),\ e_{\min},\ e_{\max}\Big)$$

computed in signed 128-bit integers.

| Parameter | Launch value (`udrt` per epoch) |
|---|---|
| $e_0 = e_{\max}$ | 17,280,000,000,000 |
| $e_{\min}$ | 8,640,000,000,000 |
| $P$ | 17,280,000,000,000 |
| $u^{*}$ | 500,000 |

The controller's code also contains integral, derivative and volatility terms. Their launch gains are zero and the volatility input is fixed at zero, so only the proportional term above is active.

### 6.3 Resulting schedule

Dividing by $n$ gives issuance per block:

| Epoch utilization | DRT per block | DRT per epoch |
|---|---|---|
| 50% or less | 1,000 | 17,280,000 |
| 75% | 750 | 12,960,000 |
| 100% | 500 | 8,640,000 |

- **Issuance falls as usage rises.** Between 50% and 100% utilization the decline is linear.
- **Annual bounds** at 5 seconds per block: at most $1{,}000 \times 17{,}280 \times 365 = 6{,}307{,}200{,}000$ DRT, and at least $3{,}153{,}600{,}000$ DRT.

### 6.4 Epoch split

For an epoch emission $e$:

$$v = \left\lfloor \frac{4e}{10} \right\rfloor \qquad s = \left\lfloor \frac{3e}{10} \right\rfloor \qquad t = \left\lfloor \frac{3e}{10} \right\rfloor \qquad r = e - v - s - t$$

| Pool | Share | Recipient |
|---|---|---|
| $v$ | 40% | Validators |
| $s$ | 30% | Stakers |
| $t$ | 30% | Treasury pool |
| $r$ | rounding remainder | Issuance reserve |

### 6.5 Per-block release

A pool of size $p$ is released over the $n$ blocks of its epoch. At block offset $o \in [0, n)$ the amount released is

$$\left\lfloor \frac{p}{n} \right\rfloor + \begin{cases} 1 & \text{if } o < p \bmod n \\ 0 & \text{otherwise} \end{cases}$$

The amounts sum to exactly $p$. The epoch of block height $h$ is $\lfloor (h-1)/n \rfloor$.

### 6.6 Validator rewards

Each block's validator amount $V$ is divided among active validators by voting power. Validator $j$ with power $w_j$ out of total $W$ is credited

$$\left\lfloor \frac{V \times w_j}{W} \right\rfloor$$

to its operator's owner account. Floor remainders, and the whole amount if every validator has zero power, go to a validator payout reserve.

### 6.7 Staking rewards

Each block's staking amount $S$ is divided among owners with stake bonded to an active validator. An owner with bonded stake $a_k$ out of eligible total $A$ is credited

$$\left\lfloor \frac{S \times a_k}{A} \right\rfloor .$$

- **No commission.** Validators take no cut of stakers' rewards.
- **No compounding index.** Each owner has an unpaid balance that grows block by block. A single claim transaction pays out both the validator and the staking balance.
- **Remainders** from the floor go to a rounding reserve. If no stake is eligible in a block, that block's amount goes to an inactive reserve.

### 6.8 Treasury and reserve pools

The treasury pool and the issuance, rounding and inactive reserves are credited by the rules above. **No transaction in v1 debits them.** They accumulate until a root-signed upgrade adds a way to spend them. They are counted in DRT supply.

---

## 7. Staking, unbonding and penalties

### 7.1 Bonding

Bonding, unbonding and claiming are ordinary transactions. An owner bonds DGT to one validator and keeps ownership of it.

### 7.2 Unbonding

An unbond requested at height $H$ takes effect at $H + 2$. Let $h_0 = H + 1$ be the last height at which the stake was exposed, and $t_0$ that block's time. The unbond becomes withdrawable when all three hold:

- height $> h_0 + 241{,}920 + 720$
- time $> t_0 + 1{,}209{,}600\ \mathrm{s} + 3{,}600\ \mathrm{s}$
- no penalty affecting it is unsettled

That is 14 days plus one hour. It is the only period that is checked in seconds as well as blocks.

### 7.3 Penalties

| Fault | Penalty |
|---|---|
| Duplicate vote, first offence | 5% of stake; the validator is removed permanently |
| Light-client attack | None; evidence is recorded |
| Downtime | None |

For a duplicate vote, each owner with amount $a$ bonded to the validator at the fault height loses

$$\left\lfloor \frac{a \times 1}{20} \right\rfloor .$$

- **Delegators are penalized equally.** The deduction applies to self-bond, delegated stake and time-locked stake alike.
- **Penalized DGT is not burned.** It moves to an escrow that no transaction can spend, so DGT supply is unchanged.
- **Removal is permanent.** The validator's consensus key can never be registered again.

### 7.4 Validator set

One validator at launch. At most 16 active validators (launch value), which governance may set between 4 and 32. Registration is open only to approved operators. Details are in the *Technical Whitepaper §6.4*.

---

## 8. Governance economics

Thresholds use one function, in basis points:

$$\operatorname{req}(x, \mathit{bps}) = \left\lceil \frac{x \times \mathit{bps}}{10{,}000} \right\rceil$$

Let $T$ be total voting weight, and let $\mathit{yes}$, $\mathit{no}$, $\mathit{veto}$ and $\mathit{abstain}$ be the weights cast. Define turnout as their sum and $D = \mathit{yes} + \mathit{no} + \mathit{veto}$.

A proposal passes if and only if all of these hold:

| Test | Condition | Threshold |
|---|---|---|
| Quorum | $\mathit{turnout} \ge \operatorname{req}(T, 3340)$ | 33.4% |
| Some decisive vote | $D > 0$ | |
| No veto | $\mathit{veto} < \operatorname{req}(D, 3340)$ | 33.4% |
| Approval | $\mathit{yes} \ge \operatorname{req}(D, 5000)$ | 50% |

- **An exact tie passes**, because approval is "at least half".
- **Weight** is DGT bonded at the parent block. Each owner votes its own bond; there is no vote delegation.
- **Deposit.** 10,000 DGT, refunded whatever the outcome.
- **Periods.** 7 days for deposit, 7 days for voting, then a 2-day timelock.

**Scope.** Governance can change three things within genesis bounds, and one list:

- the fee profile (§5.4);
- the minimum self-bond;
- the active-validator cap;
- the approved-operator list.

It cannot change issuance, the reward split, the penalty, or supply rules. Those change only by root-signed upgrade.

---

## 9. Boundary conditions and risks

### 9.1 Concentration at genesis

- **Governance.** With 99.99% of DGT, the founder can meet quorum and approval alone by bonding. On-chain governance is under the founder's control until DGT is distributed.
- **Rewards.** With one validator, run by the founder, the whole 40% validator share is credited to the founder. The 30% staking share goes to whoever has bonded stake, initially the founder. The 30% treasury share accumulates in a pool nothing can spend.
- **Supply overhang.** All DGT in bucket accounts is transferable by the founder at any time.

### 9.2 DRT is inflationary at low and moderate use

Issuance is at least 500 DRT per block. Burn depends on fees paid.

- A block admits at most 200 signature verifications, and an ordinary transaction needs at least one.
- At the 1 DRT fee floor, a block of minimum-fee transactions therefore burns at most about 200 DRT.
- That is below the 500 DRT minimum issuance. Net supply shrinks only when average fees are well above the floor.

DRT supply should be expected to grow. With no cap, the long-run supply depends entirely on usage and on governance's fee settings.

### 9.3 Issuance responds to bytes, not to value

Utilization is measured in transaction bytes. Filling blocks with data lowers issuance for everyone, at the cost of the fees burned to do it. No price, demand or market signal enters the controller.

### 9.4 Block-time dependence

Issuance is per block. If blocks arrive faster than 5 seconds, more DRT is issued per calendar day, and every block-counted period in §2.3 is shorter in wall-clock time. If they arrive slower, the reverse.

### 9.5 Validator incentives

- **Validators earn nothing from fees.** Their revenue is issuance only, which falls as blocks fill.
- **No downtime penalty.** An offline validator forgoes nothing but is not removed; with one validator, the chain simply halts.
- **Delegators carry validator risk.** A validator's double-sign costs its delegators 5% and they have no recourse.

### 9.6 Idle pools

The treasury pool receives 30% of all issuance and cannot be spent in v1. At maximum issuance that is up to 1,892,160,000 DRT a year held outside circulation, pending a future upgrade that decides how it may be used.

### 9.7 Open inputs

- The mainnet genesis, with its account addresses, has not been built.
- The launch record and the genesis builder disagree on whether time-locked genesis balances exist.
- Bug bounty amounts are not set.

### 9.8 No external value claim

Nothing in the protocol gives DGT or DRT a price, a peg, a redemption right or a claim on any asset or revenue.

---

## 10. Supply invariants

Checked across every block:

1. $S_{\mathrm{DGT}} = 1{,}000{,}000{,}000$ DGT.
2. $S_{\mathrm{DRT}} = B + \text{issued} - \text{burned}$.
3. Each token's supply equals the sum of its disjoint holdings: liquid balances, locked balances, bonded stake, reward pools, penalty escrow, the treasury pool and the reserves.
4. A block commits all of its state changes or none.

---

## 11. Post-v1 Economic Evolution (Roadmap)

**Nothing in this section exists in mainnet v1.** These are research directions. None has a specification, a date or a commitment, and each would require a root-signed upgrade with public notice.

- **Treasury spending.** A governed way to spend the treasury pool and the reserves.
- **Validator-set expansion economics.** Sets larger than 32, open registration, a ranked active set, commission, and penalties for downtime.
- **Contract execution gas.** If a contract runtime is added, a metering model for it.
- **Demand-responsive fees.** A gas price that adjusts to congestion, and transaction prioritization.
- **Price or data oracles.** Any external data feed would be a new trust assumption and would need its own specification and review before it could influence issuance or fees.
- **Governance scope.** Extending on-chain governance to parameters now reserved to root authority, and eventually to root authority itself.

---

## 12. Parameter summary

| Parameter | Value | Changeable by |
|---|---|---|
| DGT supply | 1,000,000,000 | Nobody |
| Decimals (both tokens) | 6 | Nobody |
| DRT bootstrap | 1,000,000 | Fixed at genesis |
| Gas price | 10 `udrt` | Governance, bounded |
| Minimum gas | 100,000 | Governance, bounded |
| Fee floor | 1 DRT | Follows from the two above |
| Fee burn | 100% | Root upgrade |
| Account-creation fee | 10 DRT | Governance, 1 to 100 DRT |
| Epoch | 17,280 blocks | Root upgrade |
| Issuance per block | 500 to 1,000 DRT | Root upgrade |
| Reward split | 40 / 30 / 30 | Root upgrade |
| Minimum self-bond | 100,000 DGT | Governance, 10,000 to 1,000,000 |
| Active-validator cap | 16 | Governance, 4 to 32 |
| Double-sign penalty | 5% | Root upgrade |
| Unbonding | 14 days + 1 hour | Root upgrade |
| Quorum / approval / veto | 33.4% / 50% / 33.4% | Root upgrade |
| Proposal deposit | 10,000 DGT | Root upgrade |
