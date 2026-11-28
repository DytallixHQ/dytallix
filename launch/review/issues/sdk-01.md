# sdk-01: Creating or importing a wallet under an existing name deletes the old private key

Draft issue from the [AI review of the SDK and wallet](../AI_REVIEW_2026-11-28_sdk.md),
finding 1. Written by an AI model; not verified by running.

| | |
|---|---|
| Area | SDK and wallet: keystore, `dytallix wallet` |
| Commit | `5534eb4` |
| Severity | Defect (proposed: medium; a lost key that was not exported loses the account's funds) |
| Confidence | High from reading; the test below was not run |

## Where

- `sdk/crates/dytallix-sdk/src/keystore.rs:276-278`: `add_keypair` replaces
  an entry with the same name (`*existing = stored`).
- `sdk/crates/dytallix-cli/src/commands/wallet.rs:79-88`: `wallet create`
  calls `add_keypair` and `save` without checking the name.
- `sdk/crates/dytallix-cli/src/commands/wallet.rs:120-132`: `wallet import`
  does the same.
- `sdk/crates/dytallix-cli/src/commands/wallet.rs:258-263`: the default
  create name is `wallet-<unix seconds>`.
- `sdk/crates/dytallix-cli/src/commands/wallet.rs:121-127`: the default
  import name is the key file's stem.

## What is wrong

`dytallix wallet create --name main` on a keystore that already holds
`main` generates a new key and replaces the old entry. The old private key
is encrypted nowhere else, and the command prints only
`Wallet created: main`. The same happens when:

- two `wallet create` runs without `--name` start in the same second, since
  both pick `wallet-<seconds>`;
- `wallet import --key-file main.key` runs when a wallet `main` exists.

Funds at the old key's address are then unreachable unless the user
exported the key earlier. No document says the CLI replaces wallets.
Elsewhere the CLI refuses to overwrite: `wallet export` and every `write_new`
output create files only if they do not exist.

## Reproduction (proposed failing test, not run)

Add to `sdk/crates/dytallix-cli/tests/keystore_cli.rs`, using its `home`,
`passphrase_file`, `run` and `keystore` helpers:

```rust
#[test]
fn a_wallet_name_in_use_is_refused_and_its_key_kept() {
    let home = home("name-in-use");
    let pass = passphrase_file(&home, "pass", "correct horse");
    assert!(run(&home, &pass, &["wallet", "create", "--name", "main"]).status.success());
    let before = keystore(&home)["entries"][0].clone();

    let again = run(&home, &pass, &["wallet", "create", "--name", "main"]);
    assert!(!again.status.success(), "a second create under `main` must fail");

    let after = keystore(&home);
    assert_eq!(after["entries"].as_array().unwrap().len(), 1);
    assert_eq!(after["entries"][0], before, "the original key must be untouched");
}
```

At `5534eb4` the second command succeeds, and the entry's `address`,
`public_key`, `nonce` and `ciphertext` change.

## Suggested fix

- In `create_wallet` and `import_wallet`, refuse a name already in the
  keystore and name `wallet export` and a different `--name` in the message.
- Make the default create name collision-free, for example by adding a
  suffix until the name is unused or by using random hex.
- Optionally split the SDK API into `add_keypair` (refuses an existing name)
  and an explicit `replace_keypair`, so other wallets built on the SDK do not
  inherit the behaviour.

## State

Fixed on branch `claude/mainnet-phase1-957942` by `12aa4ad`, with a test that failed before the fix. Not yet merged or filed.
