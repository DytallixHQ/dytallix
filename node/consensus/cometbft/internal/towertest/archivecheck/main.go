//go:build !production

// archivecheck reads a stopped node's tower archive and prints what the end-to-end
// run asserts on: the archived heights, whether they are contiguous, how many
// records keep a LastCommit, and whether each record verifies against its own
// header. Test infrastructure only (scripts/run_tower_e2e.py).
//
//	archivecheck --home HOME
package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strconv"

	"dytallix.local/consensus/cometbft/internal/towerprune"

	dbm "github.com/cometbft/cometbft-db"
)

const blockPrefix = "tower:block:"

type report struct {
	Mode            string `json:"mode"`
	Base            int64  `json:"base"`
	Archived        int64  `json:"archived"`
	Records         int64  `json:"records"`
	Contiguous      bool   `json:"contiguous"`
	WithLastCommit  int64  `json:"with_last_commit"`
	LeafHashes      int64  `json:"leaf_hashes"`
	VerifiedHeaders int64  `json:"verified_headers"`
}

func run() error {
	home := flag.String("home", "", "the stopped node's home")
	flag.Parse()
	if *home == "" || !filepath.IsAbs(*home) || flag.NArg() != 0 {
		return errors.New("usage: archivecheck --home ABSOLUTE_HOME")
	}
	dir := filepath.Join(*home, "data")
	if _, err := os.Stat(filepath.Join(dir, "tower_archive.db")); err != nil {
		return err
	}
	db, err := dbm.NewDB("tower_archive", dbm.GoLevelDBBackend, dir)
	if err != nil {
		return err
	}
	defer db.Close()
	archive, err := towerprune.OpenArchiveForReading(db)
	if err != nil {
		return err
	}
	out := report{Mode: string(archive.Mode()), Archived: archive.ArchivedHeight(), Contiguous: true}
	// Every block key, in key order: %020d heights sort numerically.
	it, err := db.Iterator([]byte(blockPrefix), []byte("tower:block;"))
	if err != nil {
		return err
	}
	defer it.Close()
	var previous int64
	for ; it.Valid(); it.Next() {
		key := it.Key()
		if !bytes.HasPrefix(key, []byte(blockPrefix)) {
			return fmt.Errorf("unexpected key %q", key)
		}
		height, err := strconv.ParseInt(string(key[len(blockPrefix):]), 10, 64)
		if err != nil {
			return fmt.Errorf("unexpected key %q", key)
		}
		if out.Records == 0 {
			out.Base = height
		} else if height != previous+1 {
			out.Contiguous = false
		}
		previous = height
		out.Records++
		block, err := archive.Get(height)
		if err != nil {
			return err
		}
		if block.LastCommit != nil {
			out.WithLastCommit++
			out.LeafHashes += int64(len(block.LastCommit))
		}
		if err := block.VerifyAgainstHeader(); err != nil {
			return fmt.Errorf("height %d: %w", height, err)
		}
		out.VerifiedHeaders++
	}
	if err := it.Error(); err != nil {
		return err
	}
	if out.Records > 0 && previous != out.Archived {
		out.Contiguous = false
	}
	return json.NewEncoder(os.Stdout).Encode(out)
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "archivecheck:", err)
		os.Exit(1)
	}
}
