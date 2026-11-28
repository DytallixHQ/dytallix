# Proposal for P01: watching the sentry after the validator starts

Status: draft for the founder's decision. Nothing here is approved; it
changes no host, bundle or E05 value until a P01 record in `approvals/` says
so. Last open signing-safety item of the
[staging double sign](../operations/incidents/2026-11-10-staging-double-sign.md#still-open).

## The gap

Once the validator starts, only `recovery.py first-block` watches the sentry,
and only during a recovery. The monitor job's fourteen approved rules
([alert rules](../approvals/P01_E05_ALERT_RULES_2026-10-10.json)) do not
cover the validator running with no peer:

- On the validator nothing fires: it still makes blocks, so there is no halt,
  no missed block and no stale metric.
- On the sentry, `stale_metrics` and `rpc_failing` fire at severity 2 ("the
  same day"), and the outside uptime checker e-mails. Neither pages.

The test `test_alone_and_signing_without_the_isolation_rule_raises_no_alert`
(`node/tools/mainnet-preparation/test_monitor_job.py`) replays that
condition and shows no alert on the validator.

The signing guard (#134) already turns the incident's fork into a halt: a
replacement with no peer stalls at height 1, and the halt alert (severity 1)
fires. What remains is a validator that is on the real chain but alone. With
two seats its one peer is the sentry, so no client, no backup and no other
node sees the chain, and a later sentry restore has to catch up a growing
gap.

## Options

| | Option | Effect | Cost |
|---|---|---|---|
| A | **New rule `validator_isolated`**, severity 1, validator only: the engine's peer count (`dytallix_engine_p2p_peers`, already in the approved metric set) at 0 for `monitor.isolated_seconds` | Pages within minutes whenever the validator loses its last peer: a sentry crash, a partition, a firewall mistake, or a recovery's sentry failing after GO | One new E05 value and one new rule (fifteen); a planned sentry stop also pages unless it is shorter than the threshold |
| B | Raise the sentry's `rpc_failing` and `stale_metrics` to severity 1 | Pages when the sentry's node is down | Misses a partition in which the sentry still serves its stale page; severity 1 for a stale metrics file is noisy |
| C | No change | The founder's watch during a recovery, and the uptime checker's e-mail otherwise | The incident's detection gap stays open outside drills |

## Recommendation

Option A, with `monitor.isolated_seconds` = **180** (the same three minutes
as `rpc_failing_seconds` and the heartbeat checks), severity 1, escalated to
the backup person like every severity 1 alert. A peer drop or a sentry
restart under the 120-second fault target does not page; a sentry that
stays away does.

## What is built

On branch `claude/mainnet-phase1-957942`, not active:

- `host/monitor.py`: the rule, judged only when the host configuration sets
  the optional threshold `isolated_seconds`; a missing or unreadable peer
  count leaves it as it was. `host_files.py` does not render the value, so no
  bundle carries it.
- Tests: the rule fires at 180 s with severity 1, resolves when a peer
  returns, and the threshold is checked when set. Both fail without the rule.
- [Monitoring runbook](../../node/docs/operations/monitoring.md#validator-isolated):
  the section, marked proposed.

If approved: add `monitor.isolated_seconds` to `E05_VALUES.json`, render it
in `host_files.py` (`MONITOR_VALUES`), add the rule to the CI monitor drill,
and reseal the bundles.
