# consensus-01: one refused `abci_query` stops the engine

Draft issue from the [AI review of the consensus engine integration](../AI_REVIEW_2026-11-28_consensus.md), finding 1. Written by an AI model; not an audit or independent review.

| | |
|---|---|
| Area | Consensus engine integration: the ABCI bridge's `Query` |
| Commit | `5534eb4` |
| Where | `node/consensus/cometbft/cmd/dytallix-comet-bridge/application.go:292-294` |
| Severity | High |

## What is wrong

When the application refuses a query, the bridge's `Query` returns a Go error:

```go
if err := a.child.call(ctx, "query", payload, &result); err != nil {
	return nil, err
}
```

The upstream engine treats any ABCI handler error as fatal:

1. The socket server sends an exception and closes the connection (`upstream/abci/server/socket_server.go:217-221`, `:359-360`).
2. The engine's socket client stops on an exception (`upstream/abci/client/socket_client.go:180-182`).
3. `multiAppConn` sees the query client stop with an error and sends SIGTERM to the engine (`upstream/proxy/multi_app_conn.go:129-134`, `:149-152`). The engine is wired through this path (`cmd/dytallix-pqc-engine/main.go:204`).

The application refuses many ordinary inputs:

- an unknown path (`node/dytallix-fast-launch/node/src/bin/consensus_stdio.rs:160-161`);
- a malformed identifier, for example an uppercase account (`consensus_stdio.rs:98-105`);
- any height other than 0 or the current height (`consensus_settlement.rs:7280-7283`).

Anyone can reach `abci_query`:

- it is a client method (`upstream/rpc/jsonrpc/ipc/allowlist.go:21`);
- the HTTP adapter forwards path and query unfiltered (`node/consensus/pqc-http-adapter/src/lib.rs:567-574`);
- the public endpoint is that adapter (`node/docs/architecture/rpc-controls-v1.md:28-30`).

So one request stops an endpoint or a sentry. A client that sends the current height can do it by accident, if a block commits before its query arrives.

The specification says something else. `rpc-controls-v1.md:93` says a refused query gives HTTP 500 or JSON-RPC -32603, with the application's reason.

Not checked: whether systemd starts the node again after this SIGTERM.

## How to reproduce

A failing test, run as a `go test -overlay` file (it is **not in the repository**). Add it as `cmd/dytallix-comet-bridge/query_refusal_test.go`. It uses the package's existing `testChild` helper; mode `negative` answers every call with `{"ok":false,...}`.

```go
package main

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	abcicli "github.com/cometbft/cometbft/abci/client"
	abciserver "github.com/cometbft/cometbft/abci/server"
	abci "github.com/cometbft/cometbft/abci/types"
)

func TestRefusedQueryKeepsEngineConnection(t *testing.T) {
	app := &application{child: testChild(t, "negative")}
	dir, err := os.MkdirTemp("/tmp", "dq")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(dir)
	addr := "unix://" + filepath.Join(dir, "a.sock")
	server, err := abciserver.NewServer(addr, "socket", app)
	if err != nil {
		t.Fatal(err)
	}
	if err := server.Start(); err != nil {
		t.Fatal(err)
	}
	defer server.Stop()
	client := abcicli.NewSocketClient(addr, true)
	if err := client.Start(); err != nil {
		t.Fatal(err)
	}
	defer client.Stop()
	_, _ = client.Query(context.Background(), &abci.RequestQuery{Path: "/no-such-path"})
	select {
	case <-client.Quit():
		t.Fatalf("engine ABCI query client stopped after one refused query: %v", client.Error())
	case <-time.After(2 * time.Second):
	}
}
```

At `5534eb4`, from `node/consensus/cometbft`:

```text
go test -mod=readonly -run TestRefusedQueryKeepsEngineConnection ./cmd/dytallix-comet-bridge/
--- FAIL: engine ABCI query client stopped after one refused query: application query: fixture rejection
```

## Suggested fix

- The child channel already tells a refusal from a broken channel. A refusal returns `"application %s: %s"` (`main.go:148-152`); a broken channel goes through `c.fail`. Make the refusal a typed error.
- In `Query`, answer a refusal with `ResponseQuery{Code: 1, Log: reason}` and a nil error. `Prove` already does this (`application.go:282-284`). Keep returning an error for a broken channel.
- Update `rpc-controls-v1.md:93` to match: a refused query gives a nonzero result code, not a method failure.
- Check the other methods a client can reach. `CheckTx` already turns transaction errors into result codes (`consensus_settlement.rs:686-695`). `Info` errors only on node-local faults.
- Keep the test above, and add one through the HTTP adapter: an unknown path, then `status` still answers.

## State

Fixed on branch `claude/mainnet-phase1-957942` by `cfa9da2`, with a test that failed before the fix. Not yet merged or filed.
