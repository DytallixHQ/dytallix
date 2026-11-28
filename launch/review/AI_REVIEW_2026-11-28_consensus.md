# AI review, not an independent review: consensus engine integration (28 November 2026)

> **This review was written by an AI model.** It is one of the layers of
> agentic assessment that the [no independent review](../approvals/P01_E06_NO_INDEPENDENT_REVIEW_2026-11-13.json)
> decision describes. It is not an audit, not an independent review and not a
> human review, and nothing here may be cited as one.

| | |
|---|---|
| Reviewer | Claude (Anthropic), AI model |
| Model family note | **Same model family that wrote much of this code** — read as a correlated, not independent, opinion |
| Code read | `5534eb4` (base `main` at `dd9415d`) |
| Candidate | None: not frozen |
| Method | Reading the specifications, then the code against them; `go vet` and `go test` on the bridge (pass); one scratch test, run through a `go test -overlay` file outside the repository, that fails on finding 1 |

## Scope

The CometBFT fork and its bridge to the Rust application:

- `node/consensus/cometbft/cmd/dytallix-comet-bridge` (all files): Info,
  InitChain, CheckTx, PrepareProposal, ProcessProposal, FinalizeBlock,
  Commit and its retain height, Query, the snapshot methods, the evidence
  facts and the child channel.
- The Rust side of the same boundary: `consensus_settlement.rs` (prepare,
  process, finalize, commit, retain height, evidence checks, startup check,
  restore), `bin/consensus_stdio.rs` (the child protocol), and the evidence
  paths in `settlement.rs` and `runtime/penalty_custody.rs`.
- Upstream files read where the bridge depends on their behaviour: the ABCI
  socket server and client, `proxy/multi_app_conn.go`, `privval/file.go`,
  block pruning in `store/store.go`, evidence expiry, and the proposal path
  in `consensus/state.go`.
- Specifications: the fork's `README.md` and `PQC_ENGINE_INTEGRATION.md`,
  `liveness-v1.md`, `state-sync-v1.md`, `restart-v1.md`,
  `rpc-controls-v1.md` (the `abci_query` rows), `validator-recovery.md`, and
  the [staging double sign](../operations/incidents/2026-11-10-staging-double-sign.md).

**Not covered:** the rest of upstream CometBFT. Dytallix changed 41 upstream
Go files and added 35 (by the copy manifest). Of those, only `privval/file.go`
and the files above were read. Not read: the PQC transport and handshake, the
state sync reactor changes and `statesync/local.go`, the RPC dispatch and IPC
servers, `types/params.go` and `types/signable_pqc.go`. Also not covered: the
penalty arithmetic beyond its halt paths; the restart authorization's
cryptography; the HTTP adapter beyond whether it filters `abci_query`;
contracts, bridges, Core and cairn (out of mainnet v1 scope).

## Findings

| # | Severity | Finding | State |
|---|---|---|---|
| 1 | High (Defect) | **One refused `abci_query` stops the engine.** When the application refuses a query, the bridge returns a Go error from `Query` (`application.go:292-294`). The upstream socket server turns any handler error into an exception and closes the connection (`upstream/abci/server/socket_server.go:217-221`, `:359-360`). The engine's client stops on an exception (`upstream/abci/client/socket_client.go:180-182`), and `multiAppConn` then sends SIGTERM to the engine (`upstream/proxy/multi_app_conn.go:129-134`, `:149-152`). The application refuses an unknown path (`consensus_stdio.rs:160-161`), a malformed identifier (for example `consensus_stdio.rs:98-105`), and any height other than 0 or the current one (`consensus_settlement.rs:7280-7283`). `abci_query` is a client method (`upstream/rpc/jsonrpc/ipc/allowlist.go:21`). The HTTP adapter forwards path and query unfiltered (`pqc-http-adapter/src/lib.rs:566-574`), and the public endpoint is that adapter (`rpc-controls-v1.md:28-30`). So anyone can stop an endpoint or sentry with one request. A client that sends the current height can also do it by accident, if a block commits before its query arrives. `rpc-controls-v1.md:93` says the result is HTTP 500 or JSON-RPC -32603; the code does more. A scratch test shows the engine's query client stops after one refused query. Whether systemd starts the node again after this SIGTERM was not checked. Losing the sentry would leave the validator without its only peer, which is finding 1 of the [first layer](AI_REVIEW_2026-11-28.md); that link is plausible, not shown. [Draft issue](issues/consensus-01.md). | Open |
| 2 | Medium (Risk) | **A penalized duplicate vote can still stop the chain.** Under the penalty profile, a duplicate vote is checked against the application's own history: block record, block time, validator set and powers (`consensus_settlement.rs:3449-3530`), then the penalty checks (`penalty_custody.rs:837-878`). Any error there fails PrepareProposal, and the engine panics on that (`upstream/consensus/state.go:1345-1348`). It fails FinalizeBlock on every node too. The evidence stays pending, so every proposer hits it again. `liveness-v1.md` keeps this path on purpose and promises "no historical mismatch can stop a block" only for the record-only kinds. Nothing found shows the two histories disagree: the H+2 rule and the expiry rule match upstream (checked below). But a disagreement would halt the chain, not just reject a block. | Open |
| 3 | Medium (Risk) | **The last snapshot chunk may outrun the 120-second call limit.** On the last chunk the application rebuilds the state tree and runs the full startup check over the whole retained window, inside one bridge call (`consensus_settlement.rs:6972-7024`). A restored node has no checkpoint (`:7001-7004`), so the check replays every retained record (`:988-990`). The window is at least the evidence horizon: 241,920 blocks plus margins at the approved values (E05). The bridge cuts every call at 120 s (`main.go:32`). A timeout poisons the channel, and the bridge exits (`main.go:133-134`, `:238-240`). The only timing on record is 0.19 ms a block, debug build, empty blocks (`startup-checkpoint.md:108-109`). That gives about 46 s for the window; full blocks, which re-verify ML-DSA signatures, were not measured. The C5 join test restores at height 20. | Open: measure a restore at the full window |
| 4 | Low (Risk) | **The signing guard leaves H+1 open.** The guard sets the state to (H, highest round, precommit) (`host_install.py:566-582`), so the key may sign H+1 again. If the old validator signed a vote at H+1 before it was lost, safety rests on step 5 (setting aside the sentry's and endpoints' consensus logs) and on no other node holding that vote. With one validator its own precommit commits a block, so a block at H+1 that reached no peer is also possible. `validator-recovery.md:20-27` states this. It is recorded here because the incident's "Fixes" table presents the guard as the floor without the H+1 caveat. | Open (documented in the runbook) |
| 5 | Info | **The 64-fact limit holds only because of evidence size.** The bridge and the application refuse more than 64 misbehavior facts in a block (`misbehavior.go:26-27`, `consensus_settlement.rs:3373`). A refusal in PrepareProposal panics the engine. With the approved evidence limit of 65,536 bytes and ML-DSA-65 votes (each signature 3,309 bytes), a block cannot carry more than about 20 facts, so the limit cannot be reached today. Nothing ties the two values. Raising `evidence.max_bytes` would need this limit raised too. | Open |
| 6 | Info | **The fork's README lags the bridge.** The child-protocol table shows `commit` returning `{}` (`README.md:160`); the bridge requires `retain_height` (`application.go:270-277`). The misbehavior paragraph lists only `duplicate_vote` (`README.md:273`); the bridge also forwards `light_client_attack` (`misbehavior.go:41-42`). The table omits the snapshot methods. | Open |
| 7 | Info | **The runbook and the incident give different numbers.** `validator-recovery.md:29-31` says the sentry exited 92 s after its start and the replacement signed to "about 1,388". The incident record gives 18:05:50 to 18:06:55 (65 s) and heights 1 to 1,401. | Open |

## Checked and found as recorded

- **Evidence expiry matches upstream.** The application's rule (`consensus_settlement.rs:3496-3506`, `penalty_custody.rs:852-862`) expires a fact only when both the block and the time limit have passed at the parent, as `IsEvidenceExpired` does (`upstream/evidence/verify.go:309`). The engine's duration must have zero nanoseconds (`consensus_stdio.rs:216-221`), so whole seconds lose nothing.
- **Records outlast the evidence they serve.** A block record leaves only past both evidence limits plus the processing margins (`prune_plan`, `validator_lifecycle.rs:106-121`). So a fact the engine still accepts never names a pruned record. The engine keeps the headers its own evidence checks need, whatever the retain height (`upstream/store/store.go:399`).
- **Validator updates follow H+2.** Updates from block H are the difference between the sets at H+1 and H+2 (`validator_lifecycle.rs:829-841`).
- **Both evidence kinds are forwarded.** An unknown kind is refused, and ProcessProposal rejects a block whose facts are malformed (`misbehavior.go:38-48`, `application.go:204-206`).
- **CheckTx cannot stop the engine from outside.** Every transaction error becomes a result code (`admission`, `consensus_settlement.rs:686-695`; recheck at `:5917-5925`). Only node-local faults return an error.
- **Snapshots stay local.** The bridge serves snapshot files without the application lock (`snapshots.go:86-138`). A snapshot excludes the tree and the startup checkpoint (`snapshot.rs:123-124`). A restore refuses a checkpoint (`:7001-7004`) and discards itself on any failure (`consensus_settlement.rs:6972-7024`).
- **The signing state is kept.** The engine refuses to start without a signing state file (`internal/enginepqc/engine.go:522-526`). `CheckHRS` is upstream's (`privval/file.go:100-131`). The guard's state carries no signature, so it refuses every height at or below H.
- **No nondeterminism found in the consensus paths.** No `HashMap`, float, clock or random value in the bridge's payloads or in the Rust consensus paths read; clocks and floats appear only in metrics.
- **The bridge is clean.** `go vet` and `go test -mod=readonly ./cmd/dytallix-comet-bridge/` pass.

## For the next layers

- Fix finding 1, then rerun the scratch test in the draft issue as a real test.
- Read the upstream files Dytallix changed but this layer did not read (see Not covered), adversarially.
- Measure a restore at the full retained window (finding 3).

## After the review

- [consensus-01](issues/consensus-01.md): fixed by `cfa9da2` (test-first). The findings table above keeps the state at review time.
