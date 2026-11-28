# Public review guide (draft, before the freeze)

Status: draft prepared before the E06 freeze, as the [review
order](../approvals/P01_E06_REVIEW_ORDER_2026-10-10.json) asks. The review has
not started. It opens when the release candidate is frozen, and this guide is
then completed with the candidate's commit and release digests and the bounty
terms. Nothing here is a claim that the code was audited or independently
reviewed: it was not ([no independent review](../approvals/P01_E06_NO_INDEPENDENT_REVIEW_2026-11-13.json)).

## What the review is

- **30 days** of public review of the frozen release candidate, on GitHub
  issues, with a bug bounty paid in DGT from the Ecosystem bucket. The bounty's
  terms are published when the review opens; until then there are none.
- **Alongside it:** reviews of the code by AI agents, each labelled as AI and
  never presented as an independent human review ([AI reviews](#ai-reviews)).
- **Then:** every finding is fixed or answered on the record, and the founder
  signs off against a written checklist. A fix that changes consensus,
  economics, cryptography or persistence makes a new candidate and reruns the
  affected tests ([evidence rules](../MAINNET_EXECUTION_PLAN.md#evidence-and-status-rules)).

## What to review

The candidate is Mainnet v1, the current build only
([scope](../MAINNET_EXECUTION_PLAN.md#entry-gate-and-scope)): ordinary
transfers and staking, governance, recovery, emergency controls, root-signed
upgrades, state sync, the client channel and the local gateway. Contracts,
bridges and the rest of the POST MAINNET list are out of scope.

| Area | Start with | Code |
|---|---|---|
| Protocol and economics | [Mainnet v1 specification](../MAINNET_V1_SPEC.md), [SPECIFICATION.md](../../SPECIFICATION.md), [token supply model](../TOKEN_SUPPLY_MODEL.md) | `node/dytallix-fast-launch/node/src` |
| Post-quantum cryptography | [PQC architecture](../PQC_ARCHITECTURE.md), [E01 source boundary](../../node/docs/mainnet/e01-source-boundary.md) | `node/crates/runtime-crypto`, `pqc/`, the engine fork's PQC build |
| Consensus engine | [engine README](../../node/consensus/cometbft/README.md), [liveness v1](../../node/docs/architecture/liveness-v1.md) | `node/consensus/cometbft` (the fork, not upstream code) |
| State | [state root v2](../../node/docs/architecture/state-root-v2.md), [state key space v1](../../node/docs/architecture/state-keyspace-v1.md), [state sync v1](../../node/docs/architecture/state-sync-v1.md) | as above |
| Keys, recovery and root controls | [trust model](../TRUST_MODEL.md), [root kit replacement](../../node/docs/architecture/root-kit-replacement-v1.md), [validator recovery](../../node/docs/operations/validator-recovery.md) | `node/tools/mainnet-preparation/host`, the CLI's recovery commands |
| Clients | [clients v1](../../node/docs/architecture/clients-v1.md), [client channel v1](../../node/docs/architecture/client-channel-v1.md) | `sdk/` |
| Genesis and release | [genesis framework](../GENESIS_FRAMEWORK.md), [reproducible release](../../release/README.md) | `release/`, `node/tools/mainnet-preparation` |
| Operations | [runbooks](../../node/docs/operations/README.md), [monitoring](../../node/docs/operations/monitoring.md) | `node/tools/mainnet-preparation/host` |

Findings that matter most: anything that lets an attacker or a mistake break
consensus safety, mint or burn outside the rules, spend another account's
funds, bypass a root control, sign twice with a validator key, or bring
classical public-key cryptography inside the trust boundary (G35). The
[launch page](https://github.com/DytallixHQ/dytallix/blob/main/launch/simulations/dashboard.json)
and the statistical campaign's published results show what has been tested.

Known open items are listed in the [gate list](../MAINNET_GATE_MASTER.md); a
finding that repeats one is still welcome when it adds a concrete case.

## How to report

- **A vulnerability:** never in a public issue. Use the private routes in the
  [security policy](../../SECURITY.md). The issue chooser links there.
- **A bug that is not a vulnerability:** an issue with the *Review finding*
  template.
- **A specification that reads two ways:** an issue with the *Specification
  ambiguity* template. Stage 1 asks for one unambiguous specification, and the
  public review reopens it.
- **Anything else:** a blank issue, as before.

The two templates are live as soon as they are merged, before the review
window opens; findings sent before the freeze are welcome and answered the
same way. Whether they count for the bounty is part of its terms.
Each finding gets a public answer: fixed (with the commit), answered (why it
is not a defect), or deferred with its gate and reason. Duplicates are linked
to the first report, which keeps the credit.

## AI reviews

AI reviews are kept in this folder, one file per review, each headed **AI
review, not an independent review**, with the model, the commit it read, its
scope and what it did not cover. Their findings are tracked like everyone
else's. The AI that wrote them is of the same model family that wrote much
of the code, so they are a correlated opinion, not a second one.

| Review (28 November 2026, before the freeze) | Area |
|---|---|
| [AI_REVIEW_2026-11-28.md](AI_REVIEW_2026-11-28.md) | Phase 1: signing safety, state, alerts, campaign tools, records |
| [consensus](AI_REVIEW_2026-11-28_consensus.md) | Consensus engine integration |
| [pqc](AI_REVIEW_2026-11-28_pqc.md) | Post-quantum cryptography and the G35 boundary |
| [economics](AI_REVIEW_2026-11-28_economics.md) | DRT and DGT supply, staking, rewards, fees, slashing |
| [sdk](AI_REVIEW_2026-11-28_sdk.md) | SDK and the CLI wallet |
| [release](AI_REVIEW_2026-11-28_release.md) | Release (E06) |
| [genesis](AI_REVIEW_2026-11-28_genesis.md) | Genesis (E05) |

Defects they found are drafted as issues in [issues/](issues/), to be filed
when the review opens; each says whether it was fixed and by which commit.

## To complete when the review opens

- The frozen candidate's commit, release manifest and binary digests.
- The review window's start and end dates.
- The bounty's terms (amounts per severity, eligibility, payout), as P01
  approves them.
- The issue labels (`review-finding`, `spec-ambiguity`) created on the
  repository.
