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

// A query the application refuses (an unknown path, a malformed identifier,
// a historical height) is answered with a nonzero code and the reason. A Go
// error would make the engine's socket client stop and the engine exit, so
// one public request could stop a node (AI review, consensus-01).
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
	res, err := client.Query(context.Background(), &abci.RequestQuery{Path: "/no-such-path"})
	if err != nil {
		t.Fatalf("refused query returned an error: %v", err)
	}
	if res.Code != 1 || res.Log != "fixture rejection" {
		t.Fatalf("refused query answered code %d log %q", res.Code, res.Log)
	}
	select {
	case <-client.Quit():
		t.Fatalf("engine ABCI query client stopped after one refused query: %v", client.Error())
	case <-time.After(2 * time.Second):
	}
}

// A broken child channel is still fatal: the application cannot answer.
func TestBrokenChildChannelStillFailsTheQuery(t *testing.T) {
	app := &application{child: testChild(t, "trailing")}
	if _, err := app.Query(context.Background(), &abci.RequestQuery{Path: "/status"}); err == nil {
		t.Fatal("a broken child channel answered a query")
	}
}
