# Draft issue: the installer runs the unsealer before verifying the bytes it installed

*Drafted by an AI model (Claude) in the [release AI review](../AI_REVIEW_2026-11-28_release.md), finding 2. Not an audit or independent review. Not filed.*

- **Area:** Operations and runbooks
- **Commit:** `5534eb4`
- **Where:** `node/tools/mainnet-preparation/host/host_install.py:322`, `:333`, `:346`, `:382`
- **Severity:** Low

## What is wrong

`install` calls `load_bundle(bundle)` (`:322`), which reads each binary and
checks its SHA-256 against the manifest. Then it reads each binary from the
extracted bundle again to install it (`:333`):

```python
write_new(host, binary['path'], (bundle / 'bin' / binary['name']).read_bytes())
```

It runs the installed `dytallix-root-sign unseal` with the seal code typed
from paper (`:346`). Only later does `verify(bundle, host, manifest,
fresh=True)` compare the installed binaries with the manifest (`:382`).

So the binary that receives the seal code is the second read, which no check
has seen. If `bin/dytallix-root-sign` changes between `:322` and `:333`, the
seal code goes to the changed binary. The install then fails at `:382`, after
the code has already been typed.

The precondition: someone who can write to the extracted bundle directory
while the install runs. Host setup v1 has root extract the bundle at the
console, so the window is small, but the check and the use should be the
same bytes.

`stage` re-reads the same way (`:427`). There, `switch` verifies the binaries
before the node starts (`:504`) and no secret is handled in between.

## How to reproduce

Proposed failing test (`node/tools/mainnet-preparation/test_host_bundle.py`,
using `FakeHost`):

```python
def test_install_never_runs_an_unverified_unsealer(self):
    bundle, host = self.extracted_bundle('validator-1')  # as self.install() prepares it
    original = hi.load_bundle
    def swap_after_check(path, read=None):
        manifest = original(path, read)
        (Path(path) / 'bin' / hi.UNSEALER).write_bytes(b'not the release binary')
        return manifest
    with mock.patch.object(hi, 'load_bundle', swap_after_check):
        with self.assertRaises(hi.Refused):
            hi.install(bundle, host, out=lambda _: None)
    self.assertFalse(any(len(c) > 1 and c[1] == 'unseal' for c in host.commands))
```

Today `unseal` is recorded before `Refused` is raised, so the last assertion
fails.

## Suggested fix

Have `load_bundle` return the bytes it checked, or hash again what it
writes: write each binary from the checked bytes, or compare the installed
unsealer's SHA-256 with the manifest just before the `unseal` call. Do the
same in `stage` for consistency.
