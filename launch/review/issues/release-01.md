# Draft issue: most host binaries are bound by no signed record

*Drafted by an AI model (Claude) in the [release AI review](../AI_REVIEW_2026-11-28_release.md), finding 1. Not an audit or independent review. Not filed.*

- **Area:** Genesis and release
- **Commit:** `5534eb4`
- **Where:** `node/docs/architecture/host-setup-v1.md:144-145`; `release/release_manifest.py:75-78`; `node/tools/mainnet-preparation/host_files.py:656-657`; `node/tools/mainnet-preparation/host/host_install.py:101`
- **Severity:** Medium

## What is wrong

Host setup v1 says: "The bundle's release files are the ones whose manifest
SHA-512 the signed genesis binds." The release manifest, whose SHA-512 the
genesis binds, lists only the catalog binaries: the six named by
`catalog_roles` (`release_manifest.py:75`).

`host_files.py` installs every member of the build record on every host. It
takes each digest from `BUILD_RECORD.json` (`:656-657`), and only the catalog
members are checked against the manifest (`:362-366`). So 11 of the 17
installed binaries have no signed record behind them, only the build record
and the bundle's SHA-256 typed from paper:

`dytallix-root-sign`, `dytallix-control`, `dytallix-genesis-build`,
`dytallix-state-check`, `dytallix-channel-key`, `dytallix-light-export`,
`dytallix-peer-seed`, `dytallix-validator-key`, `dytallix-operator-rpc`,
`dytallix-host-config`, `dytallix`.

`dytallix-root-sign` is the installer's unsealer (`host_install.py:101`, run
at `:346`). It receives the seal code and the sealed node keys, and the backup
and history timers use it to encrypt (`host_files.py:600`, `:624`). The
README's rule, "a release's authority is the chain", does not reach it.

## How to reproduce

Run `host_files.py` on any fixture release and compare the `binaries` in a
host's `INSTALL_MANIFEST.json` with the `members` of `RELEASE_MANIFEST.json`.
Eleven names are in the first and not the second.

Proposed failing test (`node/tools/mainnet-preparation/test_host_files.py`):

```python
def test_every_installed_binary_is_in_the_signed_manifest(self):
    generated = self.generate()
    catalog = {m['sha256'] for m in json.loads(RELEASE_MANIFEST_BYTES)['members']}
    for label, host in generated.items():
        for binary in host['manifest']['binaries']:
            self.assertIn(binary['sha256'], catalog, f'{label}: {binary["name"]}')
```

This fails today on `dytallix-root-sign` and the ten others.

## Suggested fix

Choose one and update the document to match:

- Bind every installed member. List the non-catalog members in the release
  manifest, if `ManifestV2` can carry members that have no role, or in a second
  record whose digest the genesis also binds. Then make `host_files.py` refuse
  any binary not in a signed record.
- Or install only what a host needs. Bind those binaries, and correct host
  setup v1 to say which binaries are bound by the genesis and which only by
  the typed bundle SHA-256.
