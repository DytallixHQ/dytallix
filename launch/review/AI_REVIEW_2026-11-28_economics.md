# AI review, not an independent review: economics (28 November 2026)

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
| Method | Reading the specifications, then the code, looking for ways to break them; running existing tests: `cargo test -p dytallix-adaptive-emission --locked` (13 passed), and in `dytallix-fast-node --lib` the `supply` filter (20 passed) and the `configured_position_capacity`, `reward_runtime` and `penalty_custody` filters (15 passed, 1 ignored). No test was written and no file other than this one was changed. |

## Scope

DRT and DGT supply, adaptive issuance, staking and delegation, rewards, fees,
penalties, and the bounds on governed parameters. Each number in
[MAINNET_V1_SPEC.md](../MAINNET_V1_SPEC.md), [DGT tokenomics](../DGT_TOKENOMICS.md),
[DRT tokenomics](../DRT_TOKENOMICS.md), [fees v1](../../node/docs/architecture/fees-v1.md),
[penalties v1](../../node/docs/architecture/penalties-v1.md) and
[governance v1](../../node/docs/architecture/governance-v1.md) was traced to the
approved value in [E05_VALUES.json](../E05_VALUES.json) and to the code that
uses it. Code read: `node/crates/adaptive-emission`, and under
`node/dytallix-fast-launch/node/src/`: `supply.rs`, `block_lifecycle.rs`,
`runtime/issuance_timing.rs`, `runtime/reward_runtime.rs`,
`runtime/reward_allocation.rs`, `runtime/staking.rs`,
`runtime/penalty_custody.rs` (assessment, withdrawal, rounding),
`runtime/validator_lifecycle.rs` (payout weights, activation, unbond maturity),
`ordinary_validator.rs` (bond admission), `ordinary_fee_settlement.rs`,
`settlement.rs` (claims, fee burn), the charge in `recovery_fees.rs` and
`governance_execution.rs`, `governance_actions.rs`, the tally in
`runtime/governance_store.rs`, and the utilization observation in
`consensus_settlement.rs`.

**Not covered:** the controller journal in `crates/storage/src/adaptive.rs`
beyond its use by `issuance_timing.rs`; penalty `begin_block`,
`sync_lifecycle`, `prune_released`, `consolidate` and lock relief; vesting
(none at launch, and not exercised); recovery fee accounting beyond the
charge-within-cap rule; governance deposit escrow, snapshot construction and
proposal lifecycle; client and CLI fee estimation; the genesis inputs
themselves. Those need their own reading before the freeze.

## Findings

No defect was found: every number checked matches its approved value, and
every conservation rule checked holds. The two risks below are about what the
approved design allows, not about code that departs from it.

| # | Severity | Finding | State |
|---|---|---|---|
| 1 | Medium (Risk) | **Dust bonds can fill the staking capacity for good.** Bond admission refuses a new (owner, validator) pair once the chain holds `max_positions` pairs, and a new owner once `max_positions` owners hold a slot (`ordinary_validator.rs:701-703`, `runtime/validator_lifecycle.rs:959`). The only floor on a delegation is that it is not zero (`ordinary_validator.rs:668`). `max_positions` is approved at 10,000, the code maximum (`runtime/reward_runtime.rs:12, 44`), and is not governed. Once DGT and DRT circulate (at genesis the founder holds 99.99% of DGT and the DRT bootstrap), anyone can therefore bond 1 uDGT from many accounts until the pairs are full. After that every new staker, every new delegation to a new validator, and **every new validator registration** (its self-bond is a new pair) is refused with `LifecycleCapacity`, and a dust bond never frees its slot unless its owner unbonds. Cost from the approved values: an account costs the 10 DRT creation fee plus a share of a funding Send, and a bond costs at least the 1 DRT minimum fee; with 16 validators, one transaction can carry up to 16 bond actions (`max_actions` is 16 and execution accepts several validator actions in order, `ordinary_execution.rs:797-830`), so about 625 accounts, on the order of 10,000 DRT, fill the chain; with one validator it takes 10,000 accounts, about 120,000 DRT, roughly 120 blocks of issuance. Undoing it needs an upgrade. The capacity refusal itself is intended (`configured_position_capacity_is_paid_but_overflow_and_corruption_are_internal`); the missing piece is a minimum delegation or a governed bound. | Open: decide a minimum delegation (an E05 value) or accept and disclose |
| 2 | Low (Risk) | **The 500 DRT floor cannot be reached.** Utilization is transaction bytes over `epoch_blocks × max_block_bytes` (`consensus_settlement.rs:3334-3340`), and `max_block_bytes` equals the engine's `Block.MaxBytes` (1,048,576). The engine keeps part of every block for the header and the last commit (`upstream/types/block.go:288`; `upstream/state/execution.go:138-141`, which also subtracts pending evidence). With ML-DSA-65 signatures the commit costs about 3,358 bytes a validator, so full blocks measure about 99.6% with one validator and about 94.8% with 16, before per-transaction encoding. The application's own block caps do not bind first: the ordinary meter counts 1,000,000 envelope bytes (`ordinary_meter.rs:188`), and a block carries each envelope as base64 in JSON, about a third larger. Issuance at full blocks is then about 504 DRT a block with one validator and about 552 with 16, not 500. [DRT tokenomics](../DRT_TOKENOMICS.md) line 26 already says the gain is rescaled if T05 shows blocks cannot fill; the arithmetic above shows it now, and names the cause, so T05 need only confirm it. | Open: for T05 and D01-Q01 |
| 3 | Info | **Some issued DRT has no payout path.** The staking share of a block with no eligible stake goes to `inactive_reserve` (`runtime/reward_runtime.rs:414`); validator-share rounding and blocks with no eligible validator go to the payout reserve (`:330, 336`); staking rounding to `rounding_reserve`; the treasury pool waits for POST MAINNET spending. All are counted in supply and conserved, but nothing spends them. | Open: disclose in DRT tokenomics |
| 4 | Info | **A tie passes.** Approval requires `yes >= ceil(decisive × 50%)` (`runtime/governance_store.rs:176`), so equal yes and no weight passes. This follows the approved rule ("required weight rounded up"), but "approval 50%" in the public pages reads as a majority. | Open: say "at least half" where approval is described |
| 5 | Info | **Penalties round toward the staker.** Each owner's deduction is floored once over that owner's tranches (`runtime/penalty_custody.rs:204, 919`); at 1/20 an owner keeps at most 19 uDGT that a pure 5% would take; negligible. | Open |
| 6 | Info | **A faulted validator is paid until it leaves.** Its exit takes effect at H+2 after the evidence block, so it and its stakers earn for blocks H and H+1. This matches the approved H+2 exit. | Open |
| 7 | Info | `emission:circulating_supply` holds cumulative issuance, not circulating supply (`supply.rs:131`). The supply view reports it as `emitted`, but the key name misleads anyone reading state. | Open: rename at the next state-layout change, or document |
| 8 | Info | Legacy `runtime/staking.rs:147` multiplies without an overflow check. It cannot run on consensus state: the supply check refuses any nonzero legacy index or accrual under reward v2 (`supply.rs:647` and `supply.rs:706-710`). | Open: remove with the other legacy paths |

## Checked and found as recorded

- **Issuance.** The approved controller (gain 17,280,000,000,000, base and
  ceiling 17,280,000,000,000 uDRT an epoch, floor 8,640,000,000,000, target
  500,000 ppm, integral and derivative gains 0) gives exactly 1,000 DRT a
  block at or below 50% utilization, falling linearly to 500 at 100%; the
  proportional term divides exactly, so no rounding enters
  (`crates/adaptive-emission/src/lib.rs:224-230`).
- **Split and timing.** Every reachable epoch budget is a multiple of
  17,280,000, so the 40/30/30 split leaves 0 for the issuance reserve
  (`runtime/issuance_timing.rs:136`). Per-block shares sum exactly to the
  epoch budget (`:170`). Pruned journal records move their whole epoch to
  `pruned_issued`, and the complete check rebuilds the cumulative total from
  the initial budget, the journal and the pruned total.
- **DRT conservation.** Liquid balances plus withheld fees plus the four pools
  equal genesis plus emitted minus burned, checked every block; each pool's
  holding plus claims equals its cumulative issuance; the staking and
  validator pools equal what is owed plus their reserves (`supply.rs` and
  `validate_timed_pools`). Every fee moves to `supply:drt_burned` at the end
  of its block, and a state that still withholds a fee is refused.
- **DGT.** Genesis must issue exactly 1,000,000,000 DGT
  (`genesis_build.rs:588`); `supply:dgt_minted` is written only at genesis; DGT
  custody (liquid, pending, bonded, net unbonding, penalty escrow, governance
  escrow) must equal it every block. Nothing spends the penalty escrow.
- **Rewards.** Proportional division is an exact floor with no overflowing
  product (`runtime/reward_allocation.rs:43`). Each interval is staged once per
  height; a retry with other inputs is refused. A claim pays both pools and
  empties both debts, so a second claim pays zero. Positions follow the
  effective set, so an unbond stops earning when it takes effect.
- **Penalties and unbonding.** 1/20 on every tranche exposed at the fault
  height, including stake whose unbond started after it; first fault only.
  Withdrawal needs both the block and time limits plus their margins (241,920
  plus 720 blocks; 1,209,600 plus 3,600 seconds), a complete evidence batch,
  and no unsettled penalty on the entry. The engine's evidence age equals the
  lifecycle's (`config_checks.py` refuses a difference), so the engine cannot
  hand the application evidence it would reject on age grounds.
- **Fees.** Ordinary, governance and sponsored recovery charges are
  `max(gas used, minimum gas) × gas price` and never exceed the signed cap,
  because admission requires `gas limit ≥ minimum gas` and
  `cap ≥ gas limit × price`. The ordinary cap is fixed at
  `max_transaction_gas × 100`, the highest governed price
  (`genesis_build.rs:813-815`), so a raised price cannot strand large
  transactions.
- **Governed bounds.** Gas price 1 to 100; account creation fee 1 to 100 DRT;
  reference Send 0.1 to 10 DRT, checked on every proposal at the genesis
  minimum gas; minimum self-bond 10,000 to 1,000,000 DGT; active set 4 to 32.
  Each matches the specification, and execution checks the bounds again.
  Raising `max_active` is checked against the reward state's validator limit
  at execution (`governance_actions.rs:322`), and that limit is derived at
  least as large as the governed maximum.
  A change takes effect at its execution height, a recorded departure from
  governance v1 rule 3.

## For the next layers

The items under **Not covered**, then this file's findings again against the
frozen candidate. Finding 1 should be settled before the freeze, because the
fix changes admission rules.
