# sdk-02: `recovery sign` signs an operation it never shows; the file's readable fields are not tied to it

Draft issue from the [AI review of the SDK and wallet](../AI_REVIEW_2026-11-28_sdk.md),
finding 2. Written by an AI model; not verified by running.

| | |
|---|---|
| Area | SDK and wallet: `dytallix recovery` (key tooling v1, T-c) |
| Commit | `5534eb4` |
| Severity | Defect (proposed: medium; guardians are the control against account takeover, and this lets the preparer mislead them) |
| Confidence | High that the code behaves as described; medium on impact, which depends on how signers read the file |

## Where

- `sdk/crates/dytallix-cli/src/commands/recovery.rs:148-155`: an
  `OperationFile` carries `operation_id`, `operation_base64`,
  `requirements` and `request`.
- `sdk/crates/dytallix-cli/src/commands/recovery.rs:204-213`:
  `load_operation` checks only that `operation_id` is the ID of the decoded
  operation. `requirements` and `request` are taken as written.
- `sdk/crates/dytallix-cli/src/commands/recovery.rs:279-317`: `sign` checks
  the signing key against the file's `requirements` (`:289-302`), signs, and
  prints only the operation ID and role (`:314-317`).
- `sdk/docs/recovery-cli.md`, step 3: "A key the operation does not name for
  that role is refused."

## What is wrong

Recovery is multi-party and offline: one person prepares `operation.json`
and sends it to the guardians and the new key's holder. In that file the
only readable description of the action is `request` (for example
`{"action":"cancel"}`), and the only list of signers is `requirements`.
Neither is checked against `operation_base64`, the bytes actually signed.
The CLI never decodes and shows the operation: its action, account, chain,
replacement key, counters or expiry.

A dishonest preparer can therefore mislead a signer in two ways:

- **The account owner.** A `Rotate` needs only the active key in the
  operation role and the replacement's possession proof
  (`sdk/crates/dytallix-sdk/src/recovery.rs:187-191`); no guardian signs.
  The owner signs files that others prepare, for example a `stage_policy`
  that the guardians also sign. The preparer sends the owner a file whose
  `request` reads `stage_policy` while the operation rotates the account to
  the preparer's key, and the preparer signs possession with that key. The
  SDK describes `Rotate` as replacing the active key with the active key's
  signature (`recovery.rs:43-44`). If the node applies it at once, the
  account is taken over with one misled signature.
- **The guardians.** The preparer sends guardians a file whose `request`
  reads `cancel` while the operation starts a recovery to the preparer's
  key, and adds each guardian to `requirements` so that the "not named"
  check passes. With a quorum collected this way, the account moves to the
  preparer's key after the recovery delay, unless guardians cancel during
  that delay.

In both cases the signature is valid for the real operation.

The documented check, that a key the *operation* does not name is refused,
in fact uses the editable file field. `dytallix ordinary` has `inspect`,
and its `sign` prints the decoded body (`ordinary.rs:233-246`, `:413-421`).
`dytallix recovery` has neither.

## Reproduction (proposed failing test, not run)

Extend `sdk/crates/dytallix-cli/tests/recovery_cli.rs`, reusing the setup of
`guardians_sign_offline_and_a_sponsor_pays` up to the point where
`prepare` has written `op.json` for a `start` request:

```rust
// The preparer relabels the operation: the readable request now says
// "cancel", the signed bytes still start a recovery.
let mut op: Value =
    serde_json::from_str(&std::fs::read_to_string(home.join("op.json")).unwrap()).unwrap();
op["request"] = json!({"action": "cancel"});
std::fs::write(home.join("op.json"), serde_json::to_vec_pretty(&op).unwrap()).unwrap();

// A fresh output name: `sign` never overwrites, so reusing
// `guardian-0.sig.json` would fail for the wrong reason.
let signed = sign(&guardians[0], "relabelled", "operation");
assert!(!signed.status.success(), "{}", text(&signed));
assert!(
    text(&signed).contains("request"),
    "the refusal must name the request/operation mismatch: {}",
    text(&signed)
);
assert!(!home.join("relabelled.sig.json").exists());
```

Run it on a fresh `op.json`, before the guardian loop writes any signature
file, or in a test of its own. The expected message text is a placeholder
for whatever the fix chooses.

A second case: replace `requirements.guardians` with a key that the view
does not hold as a guardian, and sign with it. That signature should also be
refused, or at least reported, before it is written.

At `5534eb4` both runs succeed and write a valid signature file.

## Suggested fix

- In `load_operation`, decode the operation and check that `request` and
  `requirements` follow from it. Refuse the file otherwise. Where the
  operation does not fix the guardian set, require the signer to supply the
  target view, pinned or proved, and derive `requirements` from it with
  `recovery::build`.
- Before signing, print a decoded summary: chain ID and genesis digest,
  account address, action, replacement or policy, counters, expiry and
  operation ID. Add `recovery inspect` on the model of `ordinary inspect`.
- Check the operation's domain against the pinned chain, or name the chain
  in the output (finding 7).
- Correct `sdk/docs/recovery-cli.md` step 3 to say what is checked.
