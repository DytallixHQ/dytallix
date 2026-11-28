# Draft issue: the builder's mainnet guard checks the network field, not the chain

*Drafted by an AI model (Claude) in the [genesis AI review](../AI_REVIEW_2026-11-28_genesis.md), finding 4. Not an audit or independent review. Not filed.*

- **Area:** Genesis (E05 builder)
- **Commit:** `5534eb4`
- **Where:** `node/dytallix-fast-launch/node/src/genesis_build.rs:655-667`; `:520-527`; `build_profile.rs:62-65`
- **Severity:** Low

## What is wrong

The builder doc says the staging chain's extra `approved_operators` are
something "a mainnet genesis refuses". The code refuses them only when the
inputs' self-declared `network` is `mainnet`:

```rust
ensure!(
    inputs.approved_operators.is_empty() || inputs.network != Network::Mainnet,
    "A mainnet genesis approves only its validators' operators"
);
```

A production build allows any chain ID (`chain_id_allowed` returns true when
`PRODUCTION`), and nothing ties `network` to the chain. So inputs with chain
`dytallix-mainnet-1`, `network: testnet` and the staging campaign's
`approved_operators` should build a production genesis for the mainnet chain
ID. That genesis would have:

- testnet (`tdytallix`) addresses;
- recovery domain network code 2;
- lifecycle operators that are not genesis validators.

The resolver marks such records ineligible through the identity check. The
builder itself, which reads neither the records' status nor the resolution
report, does not refuse them.

Confidence: medium to high. This comes from reading the code and the existing
production test; I did not compile or run the production-feature build, and I
found no refusal in `validator_lifecycle.rs` or `addr.rs`.

## How to reproduce

In a production build (`--features production`), take
`fixtures/genesis-production-rehearsal/inputs.json`, set `chain_id` to
`dytallix-mainnet-1`, leave `network` as `testnet`, and add one
`approved_operators` row naming an existing account. Call `build()`.

Proposed failing test (`genesis_build_tests.rs`, beside the existing
`a_production_build_may_name_mainnet` at `:176`, which already builds the
staging rehearsal, with `network: testnet`, under chain `dytallix-mainnet-1`):

```rust
#[cfg(feature = "production")]
#[test]
fn a_mainnet_chain_id_needs_the_mainnet_network() {
    let error = refused(|v| {
        v["chain_id"] = "dytallix-mainnet-1".into();
        v["approved_operators"] =
            serde_json::json!([{"validator_id": "validator-9", "operator": "operator-1"}]);
    });
    assert!(error.contains("mainnet"), "{error}");
}
```

That existing test would then need its `network` set to `mainnet`.

## Suggested fix

In a production build, refuse a chain ID naming mainnet unless `network` is
`mainnet`. That also brings the `approved_operators` refusal into force for
any mainnet chain ID. Do not apply the reverse rule (refusing
`network: mainnet` on other chains) without changing the development
rehearsal, which uses `network: mainnet` on `dytallix-rehearsal-1`. A
stronger check compares the chain ID and network with
`launch/genesis/IDENTITY.json` or a compiled constant, with the staging chain
listed explicitly for the production rehearsal.
