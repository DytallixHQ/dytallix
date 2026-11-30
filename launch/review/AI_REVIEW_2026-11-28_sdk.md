# AI review, not an independent review: SDK and wallet (28 November 2026)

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
| Method | Reading the specifications, then the code against them; running `sdk/scripts/check_no_classical.py` (PASS, 149 packages, none prohibited) and `sdk/scripts/check_protocol_vendor.py --node-root ../node` (PASS, 41 files, node compared). **No cargo tests were run**: the `argon2` 0.5.3 crate is not in the local cache and this session had no network. Every test named below is proposed, not run. |

## Scope

`sdk/` at `5534eb4`: the `dytallix-core`, `dytallix-sdk` and `dytallix-cli`
crates and the vendored `dytallix-client-channel` and the state-proof module
of `dytallix-protocol-types`. Read against
[keystore v2](../../node/docs/architecture/keystore-v2.md),
[clients v1](../../node/docs/architecture/clients-v1.md) (K-c pinning, K-d
proofs), [client channel v1](../../node/docs/architecture/client-channel-v1.md),
[key tooling v1](../../node/docs/architecture/key-tooling-v1.md) (T-c
recovery) and `sdk/CONTRIBUTING.md`. Areas: keystore encryption and secret
handling, key generation and signing, addresses, transaction building and
chain pinning, state-proof verification, the client channel and its pin, the
recovery commands, the browser gateway, the removal of the legacy network
commands, and the absence of classical TLS (G35, triage gap 19).

**Not covered:**
- The node side of every protocol here (what the chain accepts).
- The vendored protocol codecs beyond `state_proof.rs` and the signing
  prefixes (`ordinary.rs`, `ordinary_v3.rs`, `recovery_wire.rs`,
  `recovery_sponsor.rs` were read only for their signing bytes).
- The `fips203`, `fips204`, `aes-gcm`, `argon2` and `pqcrypto` crates
  themselves, and whether they zeroize internally.
- `ordinary-browser` beyond a search for key material (its header says it
  holds no private keys, signing, RNG or network I/O, and the search agrees).
- Governance and stake command details, `control.rs`, the
  `dytallix-ordinary-local` binary, release packaging, and the frozen
  candidate.
- Running anything: no tests, no binaries, no hosts.

## Findings

Every finding is open. Two are defects with draft issues.

| # | Severity | Finding | State |
|---|---|---|---|
| 1 | Defect | **Creating or importing a wallet under an existing name deletes the old private key without warning.** `Keystore::add_keypair` replaces a same-name entry (`sdk/crates/dytallix-sdk/src/keystore.rs:276-278`), and neither `wallet create` (`sdk/crates/dytallix-cli/src/commands/wallet.rs:79-88`) nor `wallet import` (`wallet.rs:120-132`) checks first. The default names make it easy to hit: `wallet-<unix seconds>` (`wallet.rs:258-263`), so two creates in one second collide, and an import takes the key file's stem (`wallet.rs:121-127`), so importing `main.key` replaces `main`. No document says the CLI replaces wallets, and `wallet export` refuses to overwrite a file. [Draft issue sdk-01](issues/sdk-01.md). | Open |
| 2 | Defect | **`recovery sign` signs an operation it never shows, and the readable parts of the operation file are not tied to it.** `load_operation` checks only that `operation_id` matches `operation_base64` (`sdk/crates/dytallix-cli/src/commands/recovery.rs:204-213`). The file's `request` and `requirements` are not compared with the decoded operation. `sign` checks the key against the file's own `requirements` and prints only the ID and role (`recovery.rs:279-317`). Whoever prepares the file can show the account owner a harmless `request` (say `stage_policy`) while the bytes are a `Rotate` to the preparer's key. A `Rotate` needs only the owner's signature and the new key's possession proof (`sdk/crates/dytallix-sdk/src/recovery.rs:187-191`). The preparer can also show guardians `cancel` while the bytes start a recovery, adding them to `requirements` so the "key not named" check passes. `sdk/docs/recovery-cli.md` says "A key the operation does not name for that role is refused", but the check uses the editable file field. `ordinary` has `inspect`; `recovery` has no equivalent. [Draft issue sdk-02](issues/sdk-02.md). | Open |
| 3 | Risk | **Private key bytes are not wiped from memory.** `DytallixKeypair` keeps the private key in a plain `Vec<u8>` and has no `Drop` (`sdk/crates/dytallix-core/src/keypair.rs:99-103`). `from_keypair` copies the decrypted key into it (`keypair.rs:266-270`, called from `keystore.rs:315`). The keystore wipes its own copies (`keystore.rs:72`, `:84`, `:572-589`), but the key the caller uses is never wiped. `wallet import` keeps plain copies of the file (`wallet.rs:95-106`: `raw`, `raw.clone()`, the decoded `bytes`), and a version 1 file is read into an ordinary `String` (`keystore.rs:121`). keystore v2 does not require wiping, so this is a gap in hygiene, not in the specification. | Open |
| 4 | Risk | **A "committed" result rests on an unproven receipt.** The one-step write reports `committed: true` with the receipt's outcome and charge (`sdk/crates/dytallix-cli/src/commands/consensus.rs:419-429`). The receipt comes from `query_receipt`, which is the node's report (`sdk/crates/dytallix-sdk/src/ordinary_client.rs:636-651`). `validate_receipt` ties it to the signed envelope, not to the application hash. v3 writes rely on `wait_for_spent_nonce` in the same way (`ordinary_client.rs:551-569`). The recovery receipt, by contrast, is proved (`ordinary_client.rs:627-635`). A dishonest endpoint can report success for a transaction it never relayed. | Open |
| 5 | Risk | **Concurrent CLI runs can lose a key.** `save` writes the whole file through a fixed temporary path with no lock (`keystore.rs:375-428`, `:606-623`; the temporary is removed first at `:609`). Two `wallet create` runs that overlap each load the file, add a key and save; the later save drops the earlier key. | Open |
| 6 | Risk | **`wallet import` uses the import path its own documentation advises against.** It calls `DytallixKeypair::from_private_key` (`wallet.rs:107`), whose documentation (`keypair.rs:171-177`) says that path "can assert on inconsistent secret components" and recommends `from_keypair`. Whether a crafted file can make the CLI panic was not run. The import path also reads the key file without the owner-only check or size bound that `--key-file` signing applies (`sdk/crates/dytallix-cli/src/commands/mod.rs:128-130`, against `read_json(path, true)` at `sdk/crates/dytallix-cli/src/commands/ordinary.rs:447`). | Open |
| 7 | Risk | **Recovery views and operations are not checked against the pinned chain.** The one-step flows check the profile view against the pin and require the account view to share its committed context (`ordinary_client.rs:253-264`). No recovery path does anything similar: `query_recovery_account` is the node's report with no pin (`ordinary_client.rs:587-603`), and `recovery query`, `sign` and `sponsor` never load the pin (`recovery.rs:236-251`, `:279-317`, `:364-409`). A signer is never told which chain an operation is for. The domain in the signing bytes limits a signature to the chain it names, so this widens finding 2 rather than standing alone. | Open |
| 8 | Info | **The keystore's `active` field is not authenticated.** The associated data cover each entry's metadata and the check (`keystore.rs:593-602`), not `active`. Anyone who can write the file can change which wallet signs by default. Duplicate entry names are not refused at open; `keypair` takes the first match (`keystore.rs:302-306`), while `load_signing_key` refuses duplicates (`ordinary.rs:464-467`). | Open |
| 9 | Info | **The pinned chain file is written in place with the default mode.** `ChainConfig::save` uses `fs::write` (`consensus.rs:145-150`), and `~/.dytallix` is created with the default mode (`mod.rs:31-35`; `keystore.rs:625-630`). The pin is not secret, but it is the trust root for every write, and the keystore file itself is written atomically with mode 0600. | Open |
| 10 | Info | **A crafted keystore can demand up to 4 GiB and 64 passes of Argon2id** before the passphrase is refused (`keystore.rs:39-41`, `:509-522`). This follows the specification's ceilings. | Open |
| 11 | Info | **Some error messages are wrong.** Every `SdkError::Core` becomes "Invalid address: Bech32m checksum failed" (`mod.rs:156`), whatever the core error was. `load_signer` turns every keystore open error, including a corrupt file, into "no keystore" (`consensus.rs:302-304`). | Open |
| 12 | Info | **`crypto sign` signs any text with the account key** and no domain prefix (`sdk/crates/dytallix-cli/src/commands/crypto.rs:93-100`). It cannot forge a chain signature today: every chain signing payload begins with a prefix ending in a NUL byte (`sdk/vendor/dytallix-protocol-types/src/ordinary.rs:10`, `ordinary_v3.rs:13`, `recovery_wire.rs:29-30`, `recovery_sponsor.rs:14`), and a command-line argument cannot contain one. A new payload without such a prefix would change that. | Open |
| 13 | Info | **The ML-DSA signing randomness is derived, not one of the FIPS 204 options.** `rnd` is BLAKE3 of a tag, the private key and the message (`keypair.rs:304-308`, `:413-419`). FIPS 204 names a random `rnd` (hedged) or all zeros (deterministic). A keyed hash is a sound choice, but this is a conformance note if FIPS 204 conformance is claimed for the SDK. | Open |
| 14 | Info | **`balance` and first-spend proofs trust the endpoint's own header.** `header_app_hash` does not check header signatures (`ordinary_client.rs:408-440`). This is clients v1 decision 3, and results name their hash source (`ordinary_client.rs:72-82`). | Open |

## Checked and found as recorded

- **KDF:** Argon2id v0x13 with a 32-byte key. A file below 64 MiB, 3 passes
  or 1 lane, or above the ceilings, is refused (`keystore.rs:36-41`,
  `:509-522`). The salt is 16 random bytes (`:497-508`, `:523-528`). An empty
  passphrase is refused (`:530-532`).
- **AES-256-GCM:** every seal draws a fresh random 96-bit nonce (`keystore.rs:555-571`).
  An open requires a 12-byte nonce (`:572-589`). Each entry is bound to its
  metadata by associated data, and the check by its own domain
  (`:43-44`, `:593-602`). A wrong passphrase is refused before any key is
  used (`:211-223`). Unknown fields, versions and ciphers are refused
  (`:157-163`, `:191-193`, `:463-483`).
- **Files:** the keystore is written owner-only through a temporary file and
  a rename (`keystore.rs:606-623`). `wallet export` creates a new 0600 file
  and never overwrites (`wallet.rs:138-160`). Other private outputs use
  `write_new` (`ordinary.rs:599-617`).
- **Passphrases:** typed without echo or read from an owner-only file named
  by `DYTALLIX_KEYSTORE_PASSPHRASE_FILE`. One line ending is dropped, and
  empty input or input over 1 KiB is refused
  (`sdk/crates/dytallix-cli/src/commands/passphrase.rs:16-74`). Never taken
  from an argument or an environment value. Version 1 keystores are refused
  for signing (`mod.rs:62-85`).
- **Key generation:** ML-DSA-65 from the OS RNG (`keypair.rs:120-129`). The
  keystore stores only ML-DSA-65 (`keystore.rs:261`, `:308`). An imported
  pair must sign and verify a challenge (`keypair.rs:271-279`).
- **No classical TLS (G35, gap 19):** `check_no_classical.py` PASS. The
  lockfile has no TLS or classical public-key crate. Plain HTTP refuses
  `https://`, credentials, paths and non-loopback addresses
  (`sdk/crates/dytallix-sdk/src/transport.rs:36-58`). Remote nodes are
  reached only through the client channel (`transport.rs:129-188`).
- **Client channel:** the endpoint signs the network, the client nonce, its
  key, the client's ML-KEM key and the ciphertext
  (`sdk/vendor/dytallix-client-channel/src/handshake.rs:274`). Confirmations
  are compared in constant time (`:291`, `:379`). Records use a per-direction
  key with a counter nonce and a strict sequence (`record.rs:23-27`, `:108`).
  A pin's network must equal the pinned chain ID (`consensus.rs:79-83`,
  `:122-129`).
- **Chain pinning:** every view is checked against the pin before use
  (`sdk/crates/dytallix-sdk/src/ordinary_v2.rs:166-172`;
  `ordinary_client.rs:253-311`, `:324`, `:337`). An account view must match
  the account, network and current key (`ordinary_v2.rs:217-228`). The
  signing domain must match the committed chain (`ordinary_v2.rs:296-300`).
  A refresh must stay on the captured chain (`:251-271`). The gas limit and
  fee cap have no default (`consensus.rs:246-262`).
- **State proofs (K-d):** the response key and height must be the ones asked
  for (`ordinary_client.rs:389-395`). The value, the leaf and the proof leaf
  must agree. Absence is shown by an empty position or another key's leaf
  sharing the path. Siblings are capped at 256. Node types are hashed with
  their domains
  (`sdk/vendor/dytallix-protocol-types/src/state_proof.rs:113-144`,
  `:202-229`). The application hash is recomputed from the root and anchor,
  and must equal both the reported and the trusted hash (`:149-168`,
  `:219-227`).
- **Vendoring:** `check_protocol_vendor.py --node-root ../node` PASS (both
  vendored crates match the node).
- **Legacy network:** the testnet commands are gone, and a test asserts it
  (`sdk/crates/dytallix-cli/src/main.rs:123-130`). No `legacy-network` or
  `network` feature remains.
- **Builder:** an amount with a payload is refused (`sdk/crates/dytallix-sdk/src/transaction.rs:128-133`).
- **Addresses:** a legacy D-Addr (32-byte payload, `dytallix` prefix) cannot
  decode as a v1 account address, which has a 34-byte payload and a
  length-checked network prefix
  (`sdk/vendor/dytallix-protocol-types/src/address.rs:103-130`). A D-Addr
  given as a recipient is therefore refused, not burned.
- **Recovery assembly:** every signature is verified, duplicates are
  dropped, unnamed keys and short quorums are refused, and a sponsor cannot
  pay for its own account (`sdk/crates/dytallix-sdk/src/recovery.rs:392-450`,
  `:463-530`).
- **Browser gateway:** it listens on loopback only. It refuses a foreign
  `Host`, `Origin` or `Sec-Fetch-Site` and serves a strict CSP
  (`sdk/crates/dytallix-cli/src/commands/gateway.rs:41-44`, `:302-318`). It
  relays any JSON-RPC method to the pinned endpoint (`:365-393`). As client
  channel v1 ("Browser companion") records, the node's allowlist then
  applies. `sdk/CONTRIBUTING.md` sets no secret-handling rule that a finding
  above breaks.

## For the next layers

Run the SDK workspace's tests where the crates are available. Confirm
findings 1 and 2 with the proposed tests and decide on them. Read the node's
acceptance of each payload the SDK signs. Then read this file again against
the frozen candidate.

## After the review

- [sdk-01](issues/sdk-01.md): fixed by `12aa4ad` (test-first). The findings table above keeps the state at review time.
