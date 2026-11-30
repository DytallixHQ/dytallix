# Proposal for P01: freeze the state layout (STATE-001)

Status: draft for the founder's decision. Nothing here is approved.

## Where STATE-001 stands

The [E04 triage](../../node/docs/mainnet/e04-requirement-triage.md) row:
"Commitment frozen (JMT); layout still changes; no key-space spec." The
commitment was approved on 27 September 2026 ([state root
v2](../../node/docs/architecture/state-root-v2.md)). The spec now exists:
[state key space v1](../../node/docs/architecture/state-keyspace-v1.md), with
its inventory ([state-keyspace-v1.json](../../node/docs/architecture/state-keyspace-v1.json))
and a test that walks real chains' databases and fails on any key the
inventory does not name, whose width or format differs from its family's, or
that it places in the wrong tree. 69 families: 59 committed, 10 local. The
check does not cover families no chain test produces (29 of them, the release
handover among them) or value encodings; review of the inventory diff covers
those.

What is left is a decision: when the layout stops changing, and what a change
needs after that.

## Options

| | Option | Effect |
|---|---|---|
| A | **Freeze at the E06 release candidate.** From the freeze, a change to the inventory (a new family, a renamed prefix, a new encoding) is a new candidate under the [evidence rule](../MAINNET_EXECUTION_PLAN.md#seven-simulation-runs) and, after genesis, a root-signed upgrade with a migration | The layout the public review reads is the layout that launches; the inventory diff, with the code that writes each key, is the review surface |
| B | Freeze now, before the freeze of the candidate | Same, sooner; any phase 2 fix that needs a key (for example a new alert counter kept in state) needs this decision reopened |
| C | No formal freeze; the application hash alone guards consensus | No added process; a layout change still breaks agreement between versions but is caught only by the upgrade drills |

## Recommendation

Option A. Phase 1 adds no key (this branch changes no write path), so the
inventory as committed is the candidate's unless phase 2 changes it, and the
check makes any such change visible in review. On approval the STATE-001 row
can read: "Layout frozen with the candidate (inventory and check)".

## Question for the founder

Freeze point: A, B or C.
