# Draft issue: a duplicate governance action-class row silently replaces the approved digest

*Drafted by an AI model (Claude) in the [genesis AI review](../AI_REVIEW_2026-11-28_genesis.md), finding 2. Not an audit or independent review. Not filed.*

- **Area:** Genesis (E05 resolver)
- **Commit:** `5534eb4`
- **Where:** `node/tools/mainnet-preparation/resolve_genesis_inputs.py:241-246`
- **Severity:** Low

## What is wrong

The resolver reads the records' `governance_action_classes` into a dict keyed
by class:

```python
classes = {c['class']: c['approval_digest'] for c in records['governance_action_classes']}
if set(classes) != {1, 2}: raise ValueError(...)
```

If a class appears twice, the last row wins and the earlier one is dropped
without any error. The set check still passes. The surviving digest goes into
the governance configuration as that class's P01 approval digest. The rows
also get no exact-field check, so extra or misspelled fields are ignored.

## How to reproduce

Load `fixtures/genesis-rehearsal/records.json` and append
`{"class": 1, "approval_digest": "ff" * 32}` to
`governance_action_classes`. `resolve(values, proposals, records)` succeeds,
and the inputs' class 1 `approval_digest` is `ffff…`.

Proposed failing test (`test_resolve_genesis_inputs.py`):

```python
def test_duplicate_action_class_is_refused(self):
    records = copy.deepcopy(self.records)
    records['governance_action_classes'].append({'class': 1, 'approval_digest': 'ff' * 32})
    with self.assertRaises(ValueError):
        r.resolve(self.values, self.proposals, records)
```

## Suggested fix

Require exactly two rows, each with exactly the fields `class` and
`approval_digest`, with classes `[1, 2]` and no repeats. The builder already
checks each digest's hex form (`hex_digest`, `genesis_build.rs:894`), so a
resolver-side hex check would only be defence in depth.

## State

Fixed on branch `claude/mainnet-phase1-957942` by `fbee44d`, with a test that failed before the fix. Not yet merged or filed.
