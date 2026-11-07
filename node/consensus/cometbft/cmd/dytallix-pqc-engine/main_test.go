package main

import (
	"context"
	"strings"
	"testing"
	"time"

	"dytallix.local/consensus/cometbft/internal/enginepqc"
	"dytallix.local/consensus/cometbft/internal/towerprune"
	abci "github.com/cometbft/cometbft/abci/types"
	cfg "github.com/cometbft/cometbft/config"
	"github.com/cometbft/cometbft/libs/log"
	"github.com/cometbft/cometbft/types"
)

// State sync and light block exports go together, and the trust period stays
// below the evidence age.
func TestStateSyncNeedsLightBlocksAndABoundedTrustPeriod(t *testing.T) {
	runtime := &enginepqc.Runtime{Config: cfg.DefaultConfig(), Genesis: &types.GenesisDoc{
		ChainID: "c", InitialHeight: 1, ConsensusParams: types.DefaultConsensusParams(),
	}}
	ctx, logger := context.Background(), log.NewNopLogger()
	runtime.Config.StateSync.Enable = false
	if options, err := stateSyncOption(ctx, runtime, nil, logger); err != nil || options != nil {
		t.Fatal(options, err)
	}
	if _, err := stateSyncOption(ctx, runtime, []string{t.TempDir()}, logger); err == nil {
		t.Fatal("light blocks accepted without state sync")
	}
	runtime.Config.StateSync.Enable = true
	if _, err := stateSyncOption(ctx, runtime, nil, logger); err == nil {
		t.Fatal("state sync accepted without light blocks")
	}
	// The chunk queue defaults to the node's data directory.
	runtime.Config.StateSync.TempDir = ""
	_, _ = stateSyncOption(ctx, runtime, []string{t.TempDir()}, logger)
	if runtime.Config.StateSync.TempDir != runtime.Config.DBDir() {
		t.Fatal("state sync chunks outside the node's data:", runtime.Config.StateSync.TempDir)
	}
	runtime.Config.StateSync.TrustPeriod = runtime.Genesis.ConsensusParams.Evidence.MaxAgeDuration
	_, err := stateSyncOption(ctx, runtime, []string{t.TempDir()}, logger)
	if err == nil || !strings.Contains(err.Error(), "below the evidence age") {
		t.Fatal(err)
	}
	// Within the bound, the light client needs the trusted header.
	runtime.Config.StateSync.TrustPeriod = time.Hour
	runtime.Config.StateSync.TrustHeight = 3
	runtime.Config.StateSync.TrustHash = strings.Repeat("ab", 32)
	if _, err = stateSyncOption(ctx, runtime, []string{t.TempDir()}, logger); err == nil {
		t.Fatal("state provider built without the trusted header")
	}
}

// Metrics directory and interval go together, within bounds; neither keeps
// the default no-op provider.
func TestMetricsNeedADirectoryAndABoundedInterval(t *testing.T) {
	config := cfg.DefaultConfig()
	if provider, _, timed, err := metricsOption(config, "", 0); err != nil || provider == nil || timed == nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	for _, bad := range []struct {
		dir      string
		interval time.Duration
	}{{dir, 0}, {"", time.Second}, {"relative", time.Second}, {dir, time.Millisecond}, {dir, 2 * time.Hour}, {dir + "/missing", time.Second}} {
		if _, _, _, err := metricsOption(config, bad.dir, bad.interval); err == nil {
			t.Fatal("accepted", bad)
		}
	}
	if _, write, timed, err := metricsOption(config, dir, time.Second); err != nil || write == nil || timed == nil {
		t.Fatal(err)
	}
}

// The window goes with a pruning mode other than off, and is positive.
func TestTowerPruningFlagsGoTogether(t *testing.T) {
	for _, good := range []struct {
		mode   string
		window int64
		want   towerprune.Mode
	}{{"off", 0, towerprune.ModeOff}, {"leaf_hashes", 30, towerprune.ModeLeafHashes}, {"drop_commits", 1, towerprune.ModeDropCommits}} {
		if mode, err := towerPruning(good.mode, good.window); err != nil || mode != good.want {
			t.Fatalf("%+v: %q %v", good, mode, err)
		}
	}
	for _, bad := range []struct {
		mode   string
		window int64
	}{{"off", 30}, {"leaf_hashes", 0}, {"drop_commits", -1}, {"", 0}, {"bogus", 30}} {
		if _, err := towerPruning(bad.mode, bad.window); err == nil {
			t.Fatalf("accepted %+v", bad)
		}
	}
}

type fakeQueryConn struct {
	request  *abci.RequestQuery
	response *abci.ResponseQuery
}

func (f *fakeQueryConn) Error() error { return nil }
func (f *fakeQueryConn) Echo(context.Context, string) (*abci.ResponseEcho, error) {
	return nil, nil
}
func (f *fakeQueryConn) Info(context.Context, *abci.RequestInfo) (*abci.ResponseInfo, error) {
	return nil, nil
}
func (f *fakeQueryConn) Query(_ context.Context, request *abci.RequestQuery) (*abci.ResponseQuery, error) {
	f.request = request
	return f.response, nil
}

// The pruner reads the latest committed status, and a failed query is an error.
func TestAppQueryReadsTheLatestValue(t *testing.T) {
	conn := &fakeQueryConn{response: &abci.ResponseQuery{Value: []byte(`{"certified_height":0}`)}}
	value, err := appQuery(conn)(context.Background(), towerprune.StatusPath)
	if err != nil || string(value) != `{"certified_height":0}` {
		t.Fatal(string(value), err)
	}
	if conn.request.Path != "/tower/status" || conn.request.Height != 0 || conn.request.Prove || len(conn.request.Data) != 0 {
		t.Fatalf("%+v", conn.request)
	}
	conn.response = &abci.ResponseQuery{Code: 1, Log: "tower inactive"}
	if _, err = appQuery(conn)(context.Background(), towerprune.StatusPath); err == nil || !strings.Contains(err.Error(), "tower inactive") {
		t.Fatal(err)
	}
}
