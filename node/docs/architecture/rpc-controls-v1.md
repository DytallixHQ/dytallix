# RPC controls (E04 gap 10)

Status: approved (P01, 28 September 2026: decisions below). Engineering
task E04, gap 10 of the [E04.1 triage](../mainnet/e04-requirement-triage.md)
(API-002). Production topology, budgets and rate values stay with D12-Q01
(the SRE owner); this document fixes what the node serves and what any
public gateway in front of it must do.

## Problems

| ID | Problem | Where |
| --- | --- | --- |
| R1 | The engine served CometBFT's whole safe route map: search, mempool contents, consensus dumps, peer addresses and commit-waiting broadcasts included. | `upstream/rpc/core/routes.go`, `upstream/node/rpc_ipc.go` |
| R2 | Nothing stated what a public gateway must enforce; the engine cannot terminate TLS (G35 keeps TLS out of its dependency graph). | — |
| R3 | Limits and error semantics were spread across code and undocumented. | `upstream/rpc/jsonrpc/ipc`, `pqc-http-adapter` |

## Decisions (P01, approved 28 September 2026)

1. **Two sockets.** `HOME/data/rpc.sock` serves the client allowlist; the
   loopback HTTP adapter and the supervisor use it, so it is what any
   gateway reaches. `HOME/data/rpc-operator.sock` adds diagnostics for the
   node's owner. Both are mode 0600 in a 0700 directory. Every other route
   is served on neither.
2. **Gateway contract.** The node stays on local sockets and loopback. A
   public gateway terminates TLS and enforces the contract below; client
   methods need no authentication, since transactions are signed and reads
   are public chain data. D12-Q01 sets the topology and the values.
   Gap 19 (P01, 29 September 2026) replaced the TLS gateway: the public
   endpoint is the adapter's client channel listener.

## Methods

Defined in `upstream/rpc/jsonrpc/ipc/allowlist.go`. `Select` fails when a
listed method is missing from the route map, so an upstream rename cannot
silently remove one.

| Socket | Methods |
| --- | --- |
| Client (`rpc.sock`) | `abci_info`, `abci_query`, `block`, `block_by_hash`, `block_results`, `blockchain`, `broadcast_evidence`, `broadcast_tx_sync`, `check_tx`, `commit`, `consensus_params`, `genesis_chunked`, `header`, `header_by_hash`, `health`, `status`, `tx`, `validators` |
| Operator (`rpc-operator.sock`) | the client methods, plus `consensus_state`, `dump_consensus_state`, `net_info`, `num_unconfirmed_txs` |

Served nowhere, with the reason:

| Method | Reason |
| --- | --- |
| `tx_search`, `block_search` | Unbounded index scans; explorers use blocks and receipts (interfaces v1, decision 3). |
| `unconfirmed_txs` | Exposes pending transactions and costs memory per call. |
| `broadcast_tx_commit` | Holds a connection until commitment; clients poll receipts instead. |
| `broadcast_tx_async` | Returns before CheckTx; `broadcast_tx_sync` reports admission. |
| `subscribe`, `unsubscribe`, `unsubscribe_all` | WebSocket only; the production build has no WebSocket. |
| `genesis` | Unbounded response; `genesis_chunked` serves it in bounded parts. |
| `dial_seeds`, `dial_peers`, `unsafe_flush_mempool` | Unsafe routes, already refused (`rpc.unsafe` must be false). |

The development HTTP build (default tags, `existing-http-rpc`) keeps
upstream behavior for comparison and is refused by every seed-backed and
production profile.

## Limits

Pinned in the production build:

| Limit | Value | Where |
| --- | --- | --- |
| IPC frame | 2 MiB | `ipc.MaxFrameBytes` |
| Request body | 1 MiB | `ipc.MaxRequestBodyBytes`, adapter `MAX_REQUEST_BODY` |
| Response body | 1.5 MB | `ipc.MaxResponseBodyBytes`, adapter `MAX_RESPONSE_BODY` |
| Connections per socket | 32 | `ipc.MaxConnections`, adapter `MAX_CONNECTIONS` |
| Request deadline | 10 s | `ipc.RequestTimeout`, adapter `DEADLINE` |
| JSON-RPC batch | 10 | `NewHandler` |
| HTTP headers | 64, 64 KiB | adapter `MAX_HEADERS`, `MAX_HEADER_BYTES` |
| ABCI query path | at most 1024 hex characters for state keys; identifiers checked per path | `consensus_stdio::query_path` |

The adapter's values are ceilings (E04 gap 13, P01 28 September 2026). An
operator can lower each one, never raise it: `--max-connections`,
`--max-request-body-bytes`, `--max-response-body-bytes`, `--max-headers`,
`--max-header-bytes` (at least 8192, Hyper's smallest buffer) and
`--deadline-ms`, each at most once. The supervisor passes them from its
optional `adapter_limits` block. The IPC frame and the engine's socket limits
stay fixed; a larger ceiling needs a new build.

## Errors

| Case | Answer |
| --- | --- |
| GET of a method not served | HTTP 404 `RPC method not found` |
| POST of a method not served | HTTP 200, JSON-RPC error -32601 (method not found) |
| Invalid parameters | GET: HTTP 500; POST: JSON-RPC -32602 |
| Method failure | GET: HTTP 500; POST: JSON-RPC -32603 |
| Batch over 10 | HTTP 400 |
| WebSocket, root browsing, URI-form POST | HTTP 501 |
| Deadline or cancellation | HTTP 504 |
| `abci_query` with `prove=true` | result code 1, log `application proofs are not qualified` (proofs come from `/state/proof`) |
| `abci_query` refused by the application (unknown path, malformed identifier, historical height) | result code 1, log the application's reason. The bridge never answers a refusal with an error, which would stop the engine's query connection and the engine (AI review consensus-01) |
| Transaction results | code 0 success, 1 refused and not charged, 2 infrastructure failure, 3 charged failure (interfaces v1) |

## Public endpoint contract

Rewritten by gap 19 (C-b). The P01 decision of 29 September 2026 allows no
TLS at a public edge. A node's public endpoint is its HTTP adapter's
[client channel](client-channel-v1.md) listener. No other node listener
faces the network. The endpoint:

1. **Serves only the client channel.** It uses ML-KEM-768 key exchange and
   an ML-DSA-65 signature by the endpoint's own key. The operator publishes
   that key's pin. There is no TLS, and no plaintext listener beyond
   loopback.
2. **Reaches only the client socket.** It forwards to `rpc.sock`, so only
   the client methods above are served, in both request forms. It never
   reaches the operator socket.
3. **Bounds each connection.** At most 64 connections in all and 4 per
   client address; flags can lower both. The request and response sizes
   and the deadline are the loopback listener's: 1 MiB, 1.5 MB and 10 s.
4. **Offers no WebSocket or upgrade,** and carries one request per
   connection.
5. **Requires no client authentication,** since transactions are signed and
   reads are public chain data. Operator access is only through the host.
6. **Logs no requests.** Its one readiness line holds the listener address
   and the key fingerprint. A log of bodies would record signed
   transactions before they are public.

A device in front of the endpoint may only pass TCP through, as a load
balancer or firewall does. It cannot terminate the channel.
- **Rates.** D12-Q01 sets the per-address handshake and request rates. The
  adapter enforces concurrency, not rates.
- **Handshake cost.** Each handshake costs the adapter one encapsulation
  and one signature, run on its single thread.

## R-a implementation notes

- **Engine.** `ipc.ServeSockets` selects both route maps and serves
  `rpc.sock` and `rpc-operator.sock`; `startRPC` in the production build
  calls it. `ipc.Listen` accepts only those two socket names.
- **Supervisor.** Before starting the engine it requires both sockets to
  be absent, and waits for the client socket. A crash leaves them behind;
  with both lifecycle leases held, the supervisor removes a leftover socket
  owned by the service user without group or other bits, and still refuses
  anything else at those paths (H4 start-path audit, finding 10). The
  state-sync harness removes both after a stop.
- **Tests.** Go: the allowlists name only real routes and exclude the
  listed methods; an excluded method is not found in both request forms;
  both sockets are created 0600 and serve their own lists; a start over
  existing sockets is refused. The supervisor refuses a leftover operator
  socket. The inventory lists both sockets.
- **End to end.** The C5 state-sync harness ran four validators on the new
  engine in a Linux container: node 3 joined by state sync (snapshot 20)
  and reached the chain's application hash at height 30.
  `tools/state-sync-join/run-in-docker.sh` now passes `--init`, which the
  harness needs.

## Steps

| Step | Content |
| --- | --- |
| R-a | Allowlists, two sockets, supervisor and harness checks, this contract, inventory entries |
