# Draft issue: the local reproduction fails on a stock Mac and lists none of its prerequisites

*Drafted by an AI model (Claude) in the [release AI review](../AI_REVIEW_2026-11-28_release.md), finding 3. Not an audit or independent review. Not filed.*

- **Area:** Genesis and release
- **Commit:** `5534eb4`
- **Where:** `release/reproduce.sh:19`, `:27-33`, `:36`; `release/build_release.py:44`; `release/README.md:85-95`
- **Severity:** Low

## What is wrong

The README tells a reviewer to run `release/reproduce.sh OUT_DIR
[CI_BUILD/SHA256SUMS]` "with Docker running". The script also needs three
things the README does not mention:

1. **Python 3.11 or later on the host.** The compare step runs on the host
   (`reproduce.sh:36`). `build_release.py` imports `tomllib` at the top
   (`:44`), which needs Python 3.11. macOS's `/usr/bin/python3` is 3.9.6, so
   after the build, which is slow under arm64 emulation, the compare fails:
   `ModuleNotFoundError: No module named 'tomllib'`.
2. **Go on the host.** `go env GOMODCACHE` (`:19`) fails without Go.
3. **Filled caches.** The build runs with `--network none` and `--offline`
   (`:27-33`), so the host's Cargo registry and Go module cache must already
   hold every locked crate and module. A reviewer who has never built the
   tree has neither.

Each failure stops the script, so none gives a false match. The harm is to
the public review: someone following the README on a Mac cannot reproduce
the release.

## How to reproduce

```text
printf '%064d  bin/x\n' 0 > A; cp A B
/usr/bin/python3 -B release/build_release.py compare A B
# ModuleNotFoundError: No module named 'tomllib'
```

Proposed failing test (`release/test_build_release.py`): run `compare` in a
subprocess whose interpreter does not provide `tomllib` (simulated by blocking
the import), and assert it still works:

```python
def test_compare_needs_only_the_standard_library_of_older_pythons(self):
    code = ("import sys; sys.modules['tomllib'] = None; sys.argv = ['x', 'compare', A, B]; "
            "import runpy; runpy.run_path('build_release.py', run_name='__main__')")
    result = subprocess.run([sys.executable, '-c', code], cwd=HERE, capture_output=True)
    self.assertEqual(result.returncode, 0, result.stderr)
```

## Suggested fix

- Import `tomllib` only inside the functions that need it, which run in the
  builder. Or run the compare inside the builder image as well.
- Add the prerequisites to the README: Python 3.11 or later if the compare
  stays on the host, Go, and how to fill the caches first (`cargo fetch
  --locked` in each workspace, `go mod download` in each module). Or offer an
  online mode that fetches inside the container.
