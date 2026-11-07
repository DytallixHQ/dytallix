package towerprune

import (
	"bytes"
	"context"
	"testing"

	dbm "github.com/cometbft/cometbft-db"
	"github.com/cometbft/cometbft/store"
	"github.com/cometbft/cometbft/types"
)

// Ruling R32. The final review: with the block store reset but the archive
// kept, the pruner must never delete a height it did not archive.

// copyDB copies every entry of src into a new in-memory database.
func copyDB(t *testing.T, src dbm.DB) dbm.DB {
	t.Helper()
	out := dbm.NewMemDB()
	it, err := src.Iterator(nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer it.Close()
	for ; it.Valid(); it.Next() {
		if err = out.Set(it.Key(), it.Value()); err != nil {
			t.Fatal(err)
		}
	}
	return out
}

// untouched fails unless every height from..to is still in the block store.
func untouched(t *testing.T, s *store.BlockStore, from, to int64) {
	t.Helper()
	if s.Base() != from {
		t.Fatalf("block store base %d, want %d", s.Base(), from)
	}
	for h := from; h <= to; h++ {
		if s.LoadBlock(h) == nil {
			t.Fatalf("height %d deleted", h)
		}
	}
}

// A block store reset onto a different chain's blocks (same chain ID, same
// heights) under a kept archive: nothing is archived from it, nothing pruned.
func TestStepRefusesAnArchiveOfOtherBlocks(t *testing.T) {
	old := newFixture(t, chainHeight)
	fresh := newSaltedFixture(t, chainHeight, types.Tx("another history"))
	if bytes.Equal(fresh.blocks.LoadBlockMeta(69).BlockID.Hash, old.blocks.LoadBlockMeta(69).BlockID.Hash) {
		t.Fatal("the fixtures hold the same blocks")
	}
	p := old.pruner(t, ModeLeafHashes, 30)
	old.status.set("certified_height", uint64(100))
	if base := step(t, p); base != 70 {
		t.Fatal(base)
	}
	fresh.db = old.db
	q := fresh.pruner(t, ModeLeafHashes, 30)
	fresh.status.set("certified_height", uint64(110))
	if _, err := q.Step(context.Background()); err == nil {
		t.Fatal("pruned a block store the archive does not hold")
	}
	untouched(t, fresh.blocks, 1, chainHeight)
	if q.Archive.ArchivedHeight() != 69 {
		t.Fatalf("archived %d", q.Archive.ArchivedHeight())
	}
}

// The same chain's blocks re-synced from height 1 under an archive whose base
// is higher: heights below the archive's base were never archived.
func TestStepRefusesABlockStoreBelowTheArchiveBase(t *testing.T) {
	f := newFixture(t, chainHeight)
	resynced := copyDB(t, f.blockDB)
	state, err := f.states.Load()
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err = f.blocks.PruneBlocks(50, state); err != nil {
		t.Fatal(err)
	}
	p := f.pruner(t, ModeLeafHashes, 30)
	f.status.set("certified_height", uint64(100))
	if base := step(t, p); base != 70 {
		t.Fatal(base)
	}
	if p.Archive.Base() != 50 {
		t.Fatalf("archive base %d", p.Archive.Base())
	}
	p.Store = store.NewBlockStore(resynced)
	if p.Store.Base() != 1 {
		t.Fatal(p.Store.Base())
	}
	f.status.set("certified_height", uint64(110))
	if _, err = p.Step(context.Background()); err == nil {
		t.Fatal("pruned heights below the archive's base")
	}
	untouched(t, p.Store, 1, chainHeight)
}

// The archive records the chain it holds and links each block to the one
// before it.
func TestArchiveRecordsIdentityAndLinksBlocks(t *testing.T) {
	blocks := linkedBlocks(t, 1, 3)
	db := dbm.NewMemDB()
	a := openArchive(t, db, ModeLeafHashes)
	if err := a.Put(mustBuild(t, blocks[0], ModeLeafHashes)); err != nil {
		t.Fatal(err)
	}
	if a.ChainID() != testChain || a.Base() != 1 {
		t.Fatalf("chain %q base %d", a.ChainID(), a.Base())
	}
	// Another chain's block at the next height.
	foreign := linkedBlocks(t, 1, 2)[1]
	foreign.LastBlockID = blocks[1].LastBlockID
	foreign.ChainID = "another-chain"
	if err := a.Put(mustBuild(t, foreign, ModeLeafHashes)); err == nil {
		t.Fatal("archived another chain's block")
	}
	// A block that does not build on the archived one.
	unlinked := blockAt(t, 2, 2)
	if err := a.Put(mustBuild(t, unlinked, ModeLeafHashes)); err == nil {
		t.Fatal("archived a block that does not follow the archived one")
	}
	if err := a.Put(mustBuild(t, blocks[1], ModeLeafHashes)); err != nil {
		t.Fatal(err)
	}
	// The identity survives a reopen, and the link is checked from the
	// stored record.
	b := openArchive(t, db, ModeLeafHashes)
	if b.ChainID() != testChain || b.Base() != 1 || b.ArchivedHeight() != 2 {
		t.Fatalf("reopened: chain %q base %d archived %d", b.ChainID(), b.Base(), b.ArchivedHeight())
	}
	if err := b.Put(mustBuild(t, blockAt(t, 3, 2), ModeLeafHashes)); err == nil {
		t.Fatal("reopened archive took an unlinked block")
	}
	if err := b.Put(mustBuild(t, blocks[2], ModeLeafHashes)); err != nil {
		t.Fatal(err)
	}
	// A block with no header hash cannot be archived.
	hashless := blockAt(t, 5, 2)
	hashless.ValidatorsHash = nil
	if err := openArchive(t, dbm.NewMemDB(), ModeLeafHashes).Put(mustBuild(t, hashless, ModeLeafHashes)); err == nil {
		t.Fatal("archived a block with no header hash")
	}
	// A block with no chain ID cannot start an archive.
	empty := blockAt(t, 5, 2)
	empty.ChainID = ""
	if err := openArchive(t, dbm.NewMemDB(), ModeLeafHashes).Put(mustBuild(t, empty, ModeLeafHashes)); err == nil {
		t.Fatal("archive started without a chain ID")
	}
	// An archive with records but no identity is refused at open.
	for _, key := range []string{baseKey, chainKey} {
		damaged := copyDB(t, db)
		if err := damaged.Delete([]byte(key)); err != nil {
			t.Fatal(err)
		}
		if _, err := OpenArchive(damaged, ModeLeafHashes); err == nil {
			t.Fatalf("opened an archive without %s", key)
		}
	}
}
