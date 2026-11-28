# AI review, not an independent review: the release build (28 November 2026)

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

## Scope

The reproducible release (E06): `release/` (the README, `build_release.py`,
`release_manifest.py`, `reproduce.sh`, `builder/Dockerfile`, `RELEASE_SET.json`
and their tests), `.github/workflows/mainnet-release.yml`, the release parts of
`mainnet.yml` and `host-install.yml`, `PROVENANCE.json`, and the host bundle:
`host_bundle.py`, the binary rows of `host_files.py`, `host/host_install.py`
and `host/install.sh`. Read against the release README,
[host setup v1](../../node/docs/architecture/host-setup-v1.md), the E06 row of
the [execution plan](../MAINNET_EXECUTION_PLAN.md) and section 6 of the
[genesis framework](../GENESIS_FRAMEWORK.md).

Method: reading code and documents; running the release tests
(`python3 -B -m unittest discover -s release -p 'test_*.py'`: 19 passed); short
scratch reproductions (a variant build record through the manifest writer; the
compare command under macOS's `/usr/bin/python3`). No release was built, no
network was used and no host was touched.

**Not covered:** whether the action SHAs match the version tags in their
comments, whether the Go SHA-256 and the base image digest match their
publishers' values, and whether Go 1.25.14 is the latest 1.25 patch (all need
the network); an actual two-build reproduction; the supervisor's runtime
check of the catalog; the root signing tools themselves; the apt cache action's
trust in cached package lists; `move.sh` and the DCO check beyond a read.

## Findings

Severity is the class (Defect, Risk, Info) and a level. Every finding is open.

| # | Severity | Finding | State |
|---|---|---|---|
| 1 | Defect (Medium) | **Most host binaries are bound by no signed record.** [Host setup v1](../../node/docs/architecture/host-setup-v1.md) (lines 144-145) says "the bundle's release files are the ones whose manifest SHA-512 the signed genesis binds". The release manifest lists only the six catalog binaries (`release_manifest.py:75-78`), but every host installs all 17 members, with each digest taken from `BUILD_RECORD.json` (`host_files.py:656-657`). The other 11 are vouched for only by the build record and the bundle's SHA-256 written on paper. One of them is `dytallix-root-sign` (`host_install.py:101`), which receives the typed seal code and encrypts the backups and history (`host_files.py:600`, `:624`). The others are `dytallix-control`, `dytallix-genesis-build`, `dytallix-state-check`, `dytallix-channel-key`, `dytallix-light-export`, `dytallix-peer-seed`, `dytallix-validator-key`, `dytallix-operator-rpc`, `dytallix-host-config` and `dytallix`. [Draft issue](issues/release-01.md). | Open |
| 2 | Defect (Low) | **The installer runs the unsealer before checking that it is the bytes it checked.** `install` checks the bundle (`host_install.py:322`). It then reads `bin/` from disk a second time to write the binaries (`:333`) and runs the installed `dytallix-root-sign unseal` with the seal code (`:346`). Only after that does it verify the installed files (`:382`). If the extracted bundle changes in that window, the seal code goes to a binary that was never checked. This needs write access to the extracted bundle during the install. [Draft issue](issues/release-02.md). | Open |
| 3 | Defect (Low) | **A reviewer on a stock Mac cannot finish the local reproduction.** `reproduce.sh:36` runs `build_release.py compare` with the host's `python3`. The script imports `tomllib` (`build_release.py:44`), which needs Python 3.11, and macOS's `/usr/bin/python3` is 3.9.6, so the compare fails with `ModuleNotFoundError` after the long emulated build. The script also needs `go` on the host (`reproduce.sh:19`) and a crate and module cache already holding every locked dependency (`:27-33`, `--network none`). The README (lines 85-95) mentions none of the three. It fails closed: no false match. [Draft issue](issues/release-03.md). | Open |
| 4 | Risk (Medium) | **The two-build check does not run when the source changes.** `mainnet-release.yml` runs on pushes to `main` and on pull requests only when `release/**` or the workflow itself changes (lines 6-16). A change to `node/`, `sdk/`, a `Cargo.lock` or a `go.sum` that breaks reproducibility passes CI. `host-install.yml` (lines 72-74) calls this workflow "the reproducibility proof (E06)", and `host-install.yml` builds the set only once. A loss of determinism would surface late: at the next release change, a tag or a manual run. | Open |
| 5 | Risk (Low) | **The E02 native job qualifies a helper built with a different Go.** The `e02-native` job reads its Go version from `node/consensus/root-authorization/go.mod` (`mainnet.yml:200-202`). That file says `go 1.22.0` and has no `toolchain` line, so the job builds `dytallix-root-verify` with Go 1.22.0 (`:219-221`). The release builds the same helper with Go 1.25.14 (`builder/Dockerfile:12`). The fixture job in the same workflow reads the cometbft `go.mod` on purpose, "the toolchain the engine job builds root-authorization with" (`:117-120`). Syscall and runtime behaviour, which the native checks measure, can change between Go releases. | Open |
| 6 | Risk (Low) | **The CI release builds have network access; the local build has none.** `mainnet-release.yml:51-55` runs the builder without `--network none`, and `build_release.py:210-211` and `:221` fetch online. Locked dependencies are verified, but a build script that downloads something would still build in CI. Only the founder's offline build (`reproduce.sh:27`) would catch it. | Open |
| 7 | Risk (Low) | **A rehearsal variant can become a manifest.** `variant` records are "never a production release" (README, lines 59-64). Yet `release_manifest.py load_record` (lines 58-69) accepts a record with a `variant` key, and the manifest written from it carries no mark of the variant. A scratch run produced a manifest and its `release_sha512` from such a record. The T8 drill needs this path (`staging_chain.py:416`, `:479`), so any fix belongs in the CLI `write` path or must show the signers a visible mark. | Open |
| 8 | Risk (Low) | **The build record names no source revision.** `BUILD_RECORD.json` (`build_release.py:233-243`) records lockfile and registry digests but no commit or tree digest. `reproduce.sh` mounts the working tree as it is (`:28`), uncommitted edits included, and nothing refuses or records a dirty tree. | Open |
| 9 | Info | Offline Go builds trust the extracted module cache. `GOPROXY=off` (`build_release.py:220`) checks `go.sum` against the cache's recorded zip hashes, not the extracted source, and `go mod verify` is not run. The README says the caches are checked against the lockfiles (lines 91-92). A tampered cache gives a mismatch, not a false match. | Open |
| 10 | Info | The bundle's layout checks compare path prefixes without normalizing them (`host_install.py:206-212`, `Host.path` at `:160-161`), so a `..` component would pass. The manifest comes from `host_files.py` and is covered by the bundle's typed SHA-256, so this is defense in depth only. | Open |
| 11 | Info | `PROVENANCE.json` still names folders `mainnet/...`, though the repository root is now that folder. Every imported component except `launch` included uncommitted work, so the code's history before 26 September 2026 cannot be checked from outside. | Open |
| 12 | Info | The SBOM lists every package in each lockfile, including ones the release does not build (`build_release.py:111-134`). It omits the in-tree cometbft fork, which `go.mod` brings in with `replace ... => ./upstream` (line 12). | Open |

## Checked and found as recorded

- The builder pins its base image by digest (`Dockerfile:8`) and Debian
  packages to a snapshot date (`:11`, `:18-28`). Go is downloaded and checked
  against a pinned SHA-256 before it is unpacked (`:30-34`). Whether these
  match their publishers' values was not checked (no network).
- `GOTOOLCHAIN=local`, `GOFLAGS=-mod=readonly`, `CGO_ENABLED=0`,
  `CARGO_INCREMENTAL=0`, `SOURCE_DATE_EPOCH=0`, `TZ` and the locale are fixed in
  the image (`Dockerfile:40-49`). Every Rust build and fetch passes `--locked`
  (`build_release.py:211-212`, `:268`).
- All four `rust-toolchain.toml` files pin 1.88.0, the builder's toolchain;
  `check_rust_pin` refuses a mismatch (`build_release.py:189-196`, tested).
- No `Cargo.lock` the release builds has a git source, and no release crate
  has a path dependency outside `node/`, `sdk/` and `release/`.
- Every external action in the four workflows and the apt-install action is
  pinned by a 40-character SHA. Only the local `./.github/actions/apt-install`
  is referenced by path.
- Every member is checked as static, with no `NEEDED` library and no
  interpreter (`build_release.py:143-148`, tested). Rust paths are remapped and
  Go builds use `-trimpath -buildvcs=false -ldflags=-buildid=`.
- The CI comparison byte-compares `SHA256SUMS`, `BUILD_RECORD.json` and
  `SBOM.json` from two runners (`mainnet-release.yml:74-79`). `compare` exits 1
  on any difference.
- `host_files.py` refuses a catalog member whose digest or size differs from
  the build record (`:362-366`). The release directory name is the first 16 hex
  digits of the manifest's SHA-512 (`:342`), so no manifest text reaches a path.
- The host bundle is a deterministic tar (sorted, root-owned, time zero;
  `host_bundle.py:69-88`), checked by the installer's own `load_bundle` before
  it is written. Its SHA-256 is written beside it.
- `install` and `switch` verify every binary's digest, mode, owner and
  immutable flag before the node is started (`host_install.py:382`, `:504`).
- The release tests pass (19).

## For the next layers

Findings 1 and 2 against the frozen candidate. A real two-build reproduction
on the candidate, plus one from a clean machine following only the README.
The network checks listed under Not covered.
