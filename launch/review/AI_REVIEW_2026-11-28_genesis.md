# AI review, not an independent review: genesis (28 November 2026)

> **This review was written by an AI model.** It is one of the layers of
> agentic assessment that the [no independent review](../approvals/P01_E06_NO_INDEPENDENT_REVIEW_2026-11-13.json)
> decision describes. It is not an audit, not an independent review and not a
> human review, and nothing here may be cited as one.

| | |
|---|---|
| Reviewer | Claude (Anthropic), AI model |
| Model family | **Same model family that wrote much of this code** — a correlated, not independent, opinion |
| Code read | `5534eb4` (branch `claude/mainnet-phase1-957942`) |
| Candidate | None: not frozen |
| Method | Reading the genesis documents and code; running `test_resolve_genesis_inputs.py` (18 passed) and `cargo test -p dytallix-fast-node --locked --lib genesis` (90 passed, 2 ignored); calling the resolver on altered copies of the committed rehearsal records in a scratch directory. No repository file was changed apart from this review and its draft issues. |

## Scope

Genesis (E05): the [genesis builder](../../node/docs/mainnet/e05-genesis-builder.md),
the [framework](../GENESIS_FRAMEWORK.md), the [E05 intake](../E05_INTAKE.md),
`E05_VALUES.json`, the historical `GENESIS_SPEC.md`,
`GENESIS_ALLOCATION_DRAFT.json` and `GENESIS_MANIFEST.json`; in code,
`genesis_build.rs`, the node's native genesis loader (`genesis.rs`), the
threshold root genesis checks (`root_genesis/threshold.rs`), and the
resolver, binding review, native checks, rehearsal records and five-holder
custody tools under `node/tools/mainnet-preparation/`.

I looked for:

- an allocation that does not equal the fixed supply;
- values outside approved bounds;
- unchecked inputs;
- encoding or digest ambiguity;
- chain ID and genesis time handling;
- the three-of-five root threshold;
- differences between `E05_VALUES.json` and the code;
- any way a rehearsal identity reaches a production genesis.

**Not covered:**

- the production-feature build and its tests (`--features production`), which I did not compile or run;
- the signature verification in the root helper (`dytallix-root-verify`);
- most of `root_genesis.rs` beyond the threshold records;
- the parts of `config_checks.py` outside the root and governance sections;
- the Go engine's genesis decoding and the engine fixture test;
- the custodian intake checkers beyond `five_holder_custody.py`;
- the host configuration generator.

## Findings

| # | Severity | Finding | State |
|---|---|---|---|
| 1 | Medium (Risk) | **Synthetic rehearsal records can reach a production-eligible build.** Production eligibility rests on the records file's own `status` string (`resolve_genesis_inputs.py:274`). I took the committed rehearsal records, changed only `status` to `ACCEPTED`, `chain_id` to `dytallix-mainnet-1`, `network` to `mainnet` and `genesis_time` to `2027-01-07T14:00:00Z`. `resolve(..., mode='production')` then returned `production_eligible: true` with 119 APPROVED values and 8 RECORD_ACCEPTED records. The inputs carried the rehearsal's SHAKE-256 keys for every account, validator and root authority. Nobody holds the private halves of those keys. Three further gaps let this through: the root keys pass into the inputs unchanged (`:254`, `:258`); no code compares them with the `emergency_authority_fragment` and `upgrade_authority_fragment` that `five_holder_custody.py:50-51` writes; and the builder reads neither the records' status nor the resolution report. If the genesis signers had real kits but the configuration carried rehearsal freeze, resume and upgrade keys, the chain could open with root controls that no one can use. Kit replacement also needs the upgrade keys. The signers' review of the published configuration is the remaining guard. Possible fixes: eligibility refuses any key `genesis_rehearsal_records.py` can derive, and the root authorities must equal the five-holder custody fragments. | Open |
| 2 | Low (Defect) | **Duplicate governance action-class rows: the last one silently wins.** `resolve_genesis_inputs.py:241` builds a dict from `governance_action_classes`. A second `class: 1` row with another digest replaces the first, and the set check still passes. Reproduced: the class 1 approval digest became the duplicate's. The rows also get no exact-field check. Draft: [genesis-01](issues/genesis-01.md). | Open |
| 3 | Low (Defect) | **The builder's own date check is incomplete.** `genesis_build.rs:489` allows days 1 to 31 in every month, so the builder accepts `2027-02-30T14:00:00Z`. The resolver lists the bad date under `identity.differences` ("day is out of range for month") but still writes the inputs. In production mode that difference makes the inputs ineligible (`resolve_genesis_inputs.py:274`), and `network_identity.py check` refuses the date at the freeze. So only a build from ineligible inputs, or from inputs not made by the resolver, would write the date. The engine would then refuse it at start. Draft: [genesis-02](issues/genesis-02.md). | Open |
| 4 | Low (Defect) | **The builder's mainnet guard checks the `network` field, not the chain.** `genesis_build.rs:657` refuses `approved_operators` only when `network` is `mainnet`. A production build, the only build that may name `dytallix-mainnet-1` (`:525`, `build_profile::chain_id_allowed`), does not tie `network` to the chain. The existing production test `a_production_build_may_name_mainnet` (`genesis_build_tests.rs:176`) builds the staging rehearsal (`network: testnet`) under chain `dytallix-mainnet-1`. Nothing I found in `validator_lifecycle.rs` refuses extra operators in production. So adding the staging campaign's operators should also build: a mainnet chain ID with testnet addresses, recovery domain code 2, and operators that genesis does not register. I did not compile the production build. The resolver marks such records ineligible through the identity check. Draft: [genesis-03](issues/genesis-03.md). | Open |
| 5 | Low (Risk) | **The node accepts a genesis that issues less than the fixed DGT total.** `genesis.rs:258` checks `dgt_total <= DGT_MAX_SUPPLY`. Only the builder (`genesis_build.rs:588`) and the binding review (`check_bindings.py:241`) require exact equality, and the review lists a shortfall under `missing`, not `errors`. A signed genesis built by any other tool could open with under-issued DGT, and nothing mints DGT later. A possible fix: require equality in production builds only, since node tests use small supplies. | Open |
| 6 | Info | **Nothing in code checks the bucket shares (30/20/15/15/20) or the five 20,000 DGT holder grants.** The builder checks only the total. `check_bindings.py` reconciles each row with its allocation record, so the shares rest on the records' approval. | Open |
| 7 | Info | **A production build never runs the node's native genesis loader** (`--verify` refuses it at `genesis_build.rs:1169`). The builder's vesting check (`:569`) covers only the amount. The node also refuses a cliff not before the vesting end (`genesis.rs:213`), a zero locked amount, and bonded stake from a lock that forbids staking (`genesis.rs:349`). `check_bindings.py` covers each of these (`n.vesting`, `locked_staking_not_permitted` at `:90`), so the binding review catches what the builder misses. | Open |
| 8 | Info | **Native genesis keeps the accounts in input order** (`genesis_build.rs:702`). The same accounts in another order give different bytes and digests. Keys are sorted only because `serde_json`'s `preserve_order` feature is off; `cargo tree` confirms it is off today. A dependency that turns it on would change every digest. The committed rehearsals would catch that, since they must rebuild byte for byte. | Open |
| 9 | Info | **`app_state_sha256` does not cover the genesis time.** Every root control's `genesis_sha256` and every recovery domain binds the native genesis, which has no time in it. A rebuild for a new genesis time therefore keeps those bindings. Only the engine genesis, the root bundle and the build digest change. This matches the doc's "new digest and new signatures", but the native digest alone does not identify one launch. | Open |
| 10 | Info | **`handover_max_signatures` is an input, not derived.** The builder doc's table (line 103) says each signature count is derived from its authority's threshold. The handover count comes from `E05_VALUES.json` (approved 3) at `genesis_build.rs:989`. Emergency and upgrade counts are derived. | Open |
| 11 | Info | **The E05 intake lags the framework and its own tables.** The section headings say 100 operational and 17 measured values; the tier table says 117 and 18. It says three hosts with 8 GB each; the framework says two seats and 4 GB servers. It says kit replacement is "to be built"; it is built. Line 45 says the founder holds every root key; five people hold one kit each. | Open |
| 12 | Info | **The genesis signer policy is a file the operator names.** The node checks that it is three of five (`threshold.rs:76`) and commits its SHA-256 in the InitChain receipt. The policy is not inside the signed bundle, so the public check is comparing the receipt's policy hash with the published policy. | Open |

## Checked and found as recorded

- **Supply.** The builder refuses DGT other than exactly 1,000,000,000,000,000 uDGT (`genesis_build.rs:588`). Account DRT must equal the approved bootstrap. Both sums are overflow-checked. Stake per account cannot exceed its DGT. `E05_VALUES.json` approves the 1,000,000 DRT bootstrap and per-epoch issuance values (`initial_epoch_budget_udrt` = `controller_base_udrt` = `max_udrt` = 17,280,000,000,000 uDRT, which is 17,280,000 DRT an epoch or 1,000 DRT a block; `min_udrt` half that). These agree with each other and with `native_checks.validate_timing`.
- **Governed bounds.** The genesis gas price, account creation fee, resource costs, reference send fee, `min_self_bond` and `max_active` must sit inside their governance bounds (`consensus_settlement.rs:520-545`). The approved values do.
- **Three of five.**
  - Emergency schema 2 requires five keys and threshold three for freeze and resume, with disjoint keys (`emergency_freeze.rs:158`).
  - Upgrade schema 2 requires the same (`upgrade/v2/upgrade.rs:101`), and handover uses the upgrade authority.
  - The root genesis signer policy requires five keys and threshold three, and accepts three to five strictly sorted signatures from policy keys only (`root_genesis/threshold.rs:76`, `:121`).
  - The binding review repeats these checks (`config_checks.py:305`, `:322`).
- **Production.** A production build refuses a genesis without root controls (`genesis_build.rs:532`).
- **Chain ID.** It is 1 to 50 characters from `[A-Za-z0-9._-]` (`:523`). A development build refuses a chain ID naming mainnet or production (`:525`).
- **Input encoding.** Amounts are canonical decimal strings (`:408`). ML-DSA-65 keys are 1,952 bytes in canonical base64 (`:455`). Duplicate origin keys, consensus keys, labels and validators are refused. Every inputs struct defined in `genesis_build.rs` denies unknown fields.
- **Engine genesis.** The values written into the hand-built engine genesis (chain ID, validator IDs and genesis time) are limited to safe characters, so the format string cannot inject JSON.
- **Rehearsal identities.** The committed production rehearsal is on `dytallix-staging-1` with testnet addresses. Its resolution is `production_eligible: false` with three identity differences listed.
- **Tests.** `test_resolve_genesis_inputs.py`: 18 passed. `cargo test -p dytallix-fast-node --locked --lib genesis`: 90 passed, 2 ignored.
- **Historical records.** `GENESIS_SPEC.md`, `GENESIS_ALLOCATION_DRAFT.json` and `GENESIS_MANIFEST.json` are marked historical and name the current documents. Their approved DGT total agrees with the builder.

## For the next layers

- Finding 1 first: decide whether eligibility should refuse derivable rehearsal keys and require the root authorities to equal the custody fragments.
- Then compile and run the production build against findings 3 and 4.
- Then repeat this file against the frozen candidate.

## After the review

- [genesis-01](issues/genesis-01.md): fixed by `fbee44d` (test-first). The findings table above keeps the state at review time.
- [genesis-02](issues/genesis-02.md): fixed by `fbee44d` (test-first). The findings table above keeps the state at review time.
