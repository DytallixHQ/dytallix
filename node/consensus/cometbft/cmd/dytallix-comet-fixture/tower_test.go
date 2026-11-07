//go:build !production

package main

import (
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"dytallix.local/consensus/cometbft/internal/towertest"

	"github.com/cometbft/cometbft/types"
)

func lifecycleInputs(t *testing.T, root, chainID string) (string, string) {
	t.Helper()
	operators := map[string]string{}
	positions := []map[string]string{}
	for i := 0; i < 5; i++ {
		id := fmt.Sprintf("validator-%d", i)
		operators[id] = fmt.Sprintf("owner-%d", i)
		if i < 4 {
			positions = append(positions, map[string]string{"owner": operators[id], "validator": id, "amount_udgt": "100"})
		}
	}
	app, _ := json.Marshal(map[string]any{"chain_id": chainID, "reward_v2": map[string]any{"positions": positions}})
	owners, _ := json.Marshal(operators)
	appPath, operatorsPath := filepath.Join(root, "app.json"), filepath.Join(root, "operators.json")
	if err := os.WriteFile(appPath, app, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(operatorsPath, owners, 0o600); err != nil {
		t.Fatal(err)
	}
	return appPath, operatorsPath
}

// The test options put a tower section, with the seed's committee key, into
// the application configuration, and the evidence limits into both the
// lifecycle section and the engine genesis that must equal it.
func TestFixtureTowerAndEvidenceOptions(t *testing.T) {
	root, err := os.MkdirTemp("/tmp", "dyt10-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(root)
	appPath, operatorsPath := lifecycleInputs(t, root, "tower-fixture")
	seedHex := strings.Repeat("42", 32)
	tower, err := fixtureTower(10, seedHex, 1000)
	if err != nil {
		t.Fatal(err)
	}
	options := fixtureOptions{Tower: tower, Evidence: &evidenceLimits{40, 55, 5, 5}}
	output := filepath.Join(root, "fleet")
	if _, err := generateWithOptions(output, appPath, "tower-fixture", "2026-01-01T00:00:00Z", 28650, operatorsPath, false, pqcLoopbackTransport, nil, options); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(filepath.Join(output, "application-config.json"))
	if err != nil {
		t.Fatal(err)
	}
	var config applicationConfig
	if err := json.Unmarshal(raw, &config); err != nil {
		t.Fatal(err)
	}
	seed, _ := hex.DecodeString(seedHex)
	key, _ := towertest.KeyFromSeed(seed)
	if config.Tower == nil || config.Tower.EpochLength != 10 || config.Tower.MaxKeyAgeEpochs != 1000 ||
		config.Tower.InitialEffectiveEpoch != 0 || !towerHasField(t, raw, "initial_effective_epoch") ||
		config.Tower.InitialCommitteeKeyHex != hex.EncodeToString(key.Public()) {
		t.Fatalf("tower section %+v", config.Tower)
	}
	l := config.Lifecycle
	if l == nil || l.EvidenceMaxAgeBlocks != 40 || l.EvidenceMaxAgeSeconds != 55 || l.ProcessingMarginBlocks != 5 || l.ProcessingMarginSeconds != 5 {
		t.Fatalf("lifecycle evidence %+v", l)
	}
	genesis, err := types.GenesisDocFromFile(filepath.Join(output, "node0", "config", "genesis.json"))
	if err != nil {
		t.Fatal(err)
	}
	if genesis.ConsensusParams.Evidence.MaxAgeNumBlocks != 40 || genesis.ConsensusParams.Evidence.MaxAgeDuration != 55*time.Second {
		t.Fatalf("engine evidence %+v", genesis.ConsensusParams.Evidence)
	}
}

// Without options the configuration has no tower section, so a fixture
// without the flags is unchanged.
func TestFixtureWithoutOptionsHasNoTower(t *testing.T) {
	encoded, err := json.Marshal(applicationConfig{})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(encoded), "tower") {
		t.Fatal("empty options added a tower section")
	}
}

func TestFixtureOptionsRefuseBadInputs(t *testing.T) {
	for _, c := range []struct {
		epoch  uint64
		seed   string
		keyAge uint64
	}{{10, "42", 1000}, {1, strings.Repeat("42", 32), 1000}, {10, strings.Repeat("42", 32), 0}, {10, strings.Repeat("zz", 32), 1}} {
		if _, err := fixtureTower(c.epoch, c.seed, c.keyAge); err == nil {
			t.Fatalf("accepted %+v", c)
		}
	}
	if err := (&evidenceLimits{40, 55, 5, 5}).apply(nil); err == nil {
		t.Fatal("evidence limits without the lifecycle fixture")
	}
	if err := (&evidenceLimits{40, 0, 5, 5}).apply(&lifecycleConfig{}); err == nil {
		t.Fatal("zero evidence age accepted")
	}
}

// towerHasField reports whether the written tower section carries field: the
// application requires every field explicitly.
func towerHasField(t *testing.T, raw []byte, field string) bool {
	t.Helper()
	var config struct {
		Tower map[string]json.RawMessage `json:"tower"`
	}
	if err := json.Unmarshal(raw, &config); err != nil {
		t.Fatal(err)
	}
	_, ok := config.Tower[field]
	return ok
}
