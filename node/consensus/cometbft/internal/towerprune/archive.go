package towerprune

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"sync"

	dbm "github.com/cometbft/cometbft-db"
)

const (
	blockKeyFormat = "tower:block:%020d"
	archivedKey    = "tower:archived"
	modeKey        = "tower:mode"
)

// ErrNotFound is returned by Get for a height that is not archived.
var ErrNotFound = errors.New("towerprune: height not archived")

// Archive stores pruned blocks, as JSON records, in a database apart from the
// block store. Heights are contiguous from the first Put. The block records
// are under "tower:block:%020d", the highest archived height (decimal) under
// "tower:archived" and the mode under "tower:mode".
type Archive struct {
	mtx      sync.RWMutex
	db       dbm.DB
	mode     Mode
	archived int64
}

// OpenArchive opens the archive in db for mode, which must be leaf_hashes or
// drop_commits. An empty database stores mode. An existing one may go from
// leaf_hashes to drop_commits (persisted) but not back: leaves dropped from
// new records cannot be recovered.
func OpenArchive(db dbm.DB, mode Mode) (*Archive, error) {
	if db == nil {
		return nil, errors.New("towerprune: nil archive database")
	}
	if mode != ModeLeafHashes && mode != ModeDropCommits {
		return nil, fmt.Errorf("towerprune: %q is not an archive mode (want leaf_hashes or drop_commits)", mode)
	}
	var archived int64
	raw, err := db.Get([]byte(archivedKey))
	if err != nil {
		return nil, err
	}
	if raw != nil {
		if archived, err = strconv.ParseInt(string(raw), 10, 64); err != nil || archived < 1 {
			return nil, fmt.Errorf("towerprune: damaged archived height %q", raw)
		}
	}
	stored, err := db.Get([]byte(modeKey))
	if err != nil {
		return nil, err
	}
	switch {
	case stored == nil && archived != 0:
		return nil, errors.New("towerprune: archive has records but no stored mode")
	case stored == nil:
		if err = db.SetSync([]byte(modeKey), []byte(mode)); err != nil {
			return nil, err
		}
	default:
		switch Mode(stored) {
		case mode:
		case ModeLeafHashes:
			if mode != ModeDropCommits {
				return nil, fmt.Errorf("towerprune: unexpected stored mode %q", stored)
			}
			if err = db.SetSync([]byte(modeKey), []byte(mode)); err != nil {
				return nil, err
			}
		case ModeDropCommits:
			return nil, fmt.Errorf("towerprune: archive is %s and cannot go back to %s", ModeDropCommits, mode)
		default:
			return nil, fmt.Errorf("towerprune: unknown stored mode %q", stored)
		}
	}
	return &Archive{db: db, mode: mode, archived: archived}, nil
}

// OpenArchiveForReading opens the archive in db with the mode it stores,
// writing nothing: an exporter reads it without setting or changing a mode.
// A database without a stored mode holds no archive and is refused.
func OpenArchiveForReading(db dbm.DB) (*Archive, error) {
	if db == nil {
		return nil, errors.New("towerprune: nil archive database")
	}
	stored, err := db.Get([]byte(modeKey))
	if err != nil {
		return nil, err
	}
	if stored == nil {
		return nil, errors.New("towerprune: database holds no tower archive")
	}
	// With the stored mode, OpenArchive only reads.
	return OpenArchive(db, Mode(stored))
}

// Mode returns the archive's mode.
func (a *Archive) Mode() Mode { return a.mode }

// ArchivedHeight returns the highest archived height, or 0 when empty.
func (a *Archive) ArchivedHeight() int64 {
	a.mtx.RLock()
	defer a.mtx.RUnlock()
	return a.archived
}

func blockKey(height int64) []byte { return []byte(fmt.Sprintf(blockKeyFormat, height)) }

// Put archives p. The first Put sets the base height; each later one must be
// ArchivedHeight()+1. A block at or below ArchivedHeight is a no-op if its
// record is identical to the stored one and an error otherwise. A new block
// must verify against its own header, carry its leaf hashes under
// leaf_hashes and none under drop_commits.
func (a *Archive) Put(p *PrunedBlock) error {
	if p == nil {
		return errors.New("towerprune: nil pruned block")
	}
	if p.Height < 1 {
		return fmt.Errorf("towerprune: invalid height %d", p.Height)
	}
	record, err := json.Marshal(p)
	if err != nil {
		return err
	}
	a.mtx.Lock()
	defer a.mtx.Unlock()

	if a.archived != 0 && p.Height <= a.archived {
		stored, err := a.db.Get(blockKey(p.Height))
		if err != nil {
			return err
		}
		switch {
		case stored == nil:
			return fmt.Errorf("towerprune: height %d is below the archive's base", p.Height)
		case bytes.Equal(stored, record):
			return nil
		}
		return fmt.Errorf("towerprune: height %d is archived with different contents", p.Height)
	}
	if a.archived != 0 && p.Height != a.archived+1 {
		return fmt.Errorf("towerprune: height %d does not follow archived height %d", p.Height, a.archived)
	}
	if (a.mode == ModeLeafHashes) != (p.LastCommit != nil) {
		return fmt.Errorf("towerprune: archive mode %s does not take a block with LastCommit present=%t",
			a.mode, p.LastCommit != nil)
	}
	if err = p.VerifyAgainstHeader(); err != nil {
		return err
	}
	batch := a.db.NewBatch()
	defer batch.Close()
	if err = batch.Set(blockKey(p.Height), record); err != nil {
		return err
	}
	if err = batch.Set([]byte(archivedKey), []byte(strconv.FormatInt(p.Height, 10))); err != nil {
		return err
	}
	if err = batch.WriteSync(); err != nil {
		return err
	}
	a.archived = p.Height
	return nil
}

// Get returns the pruned block at height, or ErrNotFound.
func (a *Archive) Get(height int64) (*PrunedBlock, error) {
	a.mtx.RLock()
	defer a.mtx.RUnlock()
	raw, err := a.db.Get(blockKey(height))
	if err != nil {
		return nil, err
	}
	if raw == nil {
		return nil, fmt.Errorf("%w: %d", ErrNotFound, height)
	}
	var p PrunedBlock
	if err = json.Unmarshal(raw, &p); err != nil {
		return nil, fmt.Errorf("towerprune: damaged record at height %d: %w", height, err)
	}
	if p.Height != height {
		return nil, fmt.Errorf("towerprune: record at height %d is for height %d", height, p.Height)
	}
	return &p, nil
}
