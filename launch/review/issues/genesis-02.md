# Draft issue: the genesis builder accepts impossible calendar dates

*Drafted by an AI model (Claude) in the [genesis AI review](../AI_REVIEW_2026-11-28_genesis.md), finding 3. Not an audit or independent review. Not filed.*

- **Area:** Genesis (E05 builder)
- **Commit:** `5534eb4`
- **Where:** `node/dytallix-fast-launch/node/src/genesis_build.rs:467-497` (the day check at `:489`)
- **Severity:** Low

## What is wrong

`genesis_time` checks the shape `YYYY-MM-DDTHH:MM:SSZ` and then accepts any
day from 1 to 31 in any month. So `2027-02-30T14:00:00Z`,
`2027-04-31T14:00:00Z` and `2026-02-29T14:00:00Z` all build.

The resolver still writes the inputs. `network_identity.time_errors` reports
"day is out of range for month" under `identity.differences`, and `resolve()`
does not refuse. In production mode that difference makes the inputs
ineligible (`resolve_genesis_inputs.py:274`), and `network_identity.py check`
refuses the date at the freeze. So the procedure catches it. The builder's
own check, which is the last one before the bytes, does not.

Only a build from ineligible inputs, or from inputs not made by the resolver,
would write the date. It goes unchanged into the engine genesis, and the
engine refuses it at start.

## How to reproduce

From the resolver: copy `fixtures/genesis-rehearsal/records.json`, set
`genesis_time` to `2027-02-30T14:00:00Z`, and call `resolve()`. It returns
inputs with that time; the report lists the error as a difference only. The
builder then accepts the inputs (read from the code, not run).

Proposed failing test (`genesis_build_tests.rs`):

```rust
#[test]
fn genesis_time_refuses_impossible_dates() {
    for t in ["2027-02-30T14:00:00Z", "2027-04-31T14:00:00Z", "2026-02-29T14:00:00Z"] {
        assert!(super::genesis_time(t).is_err(), "{t}");
    }
    assert!(super::genesis_time("2028-02-29T14:00:00Z").is_ok());
}
```

## Suggested fix

Check the day against the month's length, with leap years. `chrono` or
`time`, if already in the crate's dependencies, can parse the value exactly
and print it back, and the builder can require the same string. The resolver
should also refuse an unparseable `genesis_time` outright, not only list it.

## State

Fixed on branch `claude/mainnet-phase1-957942` by `fbee44d`, with a test that failed before the fix. Not yet merged or filed.
