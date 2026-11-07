//go:build !production

package main

import (
	"encoding/hex"
	"errors"

	"dytallix.local/consensus/cometbft/internal/towertest"
)

// towerConfig is the application's `tower` section (ConsensusConfig.tower).
type towerConfig struct {
	EpochLength            uint64 `json:"epoch_length"`
	InitialCommitteeKeyHex string `json:"initial_committee_key_hex"`
	// InitialEffectiveEpoch is 0: the fixture chain has its tower from
	// genesis.
	InitialEffectiveEpoch uint64 `json:"initial_effective_epoch"`
	MaxKeyAgeEpochs       uint64 `json:"max_key_age_epochs"`
}

// evidenceLimits replaces the lifecycle fixture's evidence ages and margins.
// The engine genesis takes the ages from the same values.
type evidenceLimits struct {
	MaxAgeBlocks, MaxAgeSeconds, MarginBlocks, MarginSeconds int64
}

// fixtureOptions are the test-only additions to a generated fixture; the zero
// value changes nothing.
type fixtureOptions struct {
	Tower    *towerConfig
	Evidence *evidenceLimits
}

// fixtureTower builds the tower section for the test committee whose key the
// seed derives (internal/towertest): the same seed drives the test certifier.
func fixtureTower(epochLength uint64, seedHex string, maxKeyAge uint64) (*towerConfig, error) {
	seed, err := hex.DecodeString(seedHex)
	if err != nil || len(seed) != towertest.SeedBytes {
		return nil, errors.New("--tower-key-seed-hex is 32 bytes of hex")
	}
	if epochLength < 2 || maxKeyAge < 1 {
		return nil, errors.New("tower epoch length is at least 2 and key age at least 1")
	}
	key, err := towertest.KeyFromSeed(seed)
	if err != nil {
		return nil, err
	}
	return &towerConfig{EpochLength: epochLength, InitialCommitteeKeyHex: hex.EncodeToString(key.Public()), MaxKeyAgeEpochs: maxKeyAge}, nil
}

// apply sets the evidence limits on a lifecycle configuration.
func (e *evidenceLimits) apply(lifecycle *lifecycleConfig) error {
	if lifecycle == nil {
		return errors.New("evidence limits require the lifecycle fixture")
	}
	if e.MaxAgeBlocks <= 0 || e.MaxAgeSeconds <= 0 || e.MarginBlocks <= 0 || e.MarginSeconds <= 0 {
		return errors.New("evidence ages and margins are positive")
	}
	lifecycle.EvidenceMaxAgeBlocks = e.MaxAgeBlocks
	lifecycle.EvidenceMaxAgeSeconds = e.MaxAgeSeconds
	lifecycle.ProcessingMarginBlocks = e.MarginBlocks
	lifecycle.ProcessingMarginSeconds = e.MarginSeconds
	return nil
}
