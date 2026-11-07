package towerprune

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"sync"

	dbm "github.com/cometbft/cometbft-db"
	"github.com/cometbft/cometbft/crypto/tmhash"
	cmtproto "github.com/cometbft/cometbft/proto/tendermint/types"
	"github.com/cometbft/cometbft/types"
)

const (
	blockKeyFormat = "tower:block:%020d"
	archivedKey    = "tower:archived"
	modeKey        = "tower:mode"
	baseKey        = "tower:base"
	chainKey       = "tower:chain"
)

// ErrNotFound is returned by Get for a height that is not archived.
var ErrNotFound = errors.New("towerprune: height not archived")

// Archive stores pruned blocks, as JSON records, in a database apart from the
// block store. Heights are contiguous from the first Put, and each block's
// LastBlockID is the hash of the archived block before it, all of one chain
// (Ruling R32). The block records are under "tower:block:%020d", the highest
// archived height (decimal) under "tower:archived", the first under
// "tower:base", the chain ID under "tower:chain" and the mode under
// "tower:mode".
type Archive struct {
	mtx      sync.RWMutex
	db       dbm.DB
	mode     Mode
	archived int64
	base     int64
	chainID  string
	// lastHash is the header hash of the block at archived.
	lastHash []byte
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
	a := &Archive{db: db, mode: mode, archived: archived}
	if archived != 0 {
		if err = a.loadIdentity(); err != nil {
			return nil, err
		}
	}
	return a, nil
}

// loadIdentity reads the base, the chain ID and the archived block's hash of
// an archive that holds records.
func (a *Archive) loadIdentity() error {
	raw, err := a.db.Get([]byte(baseKey))
	if err != nil {
		return err
	}
	if raw == nil {
		return errors.New("towerprune: archive has records but no base height; rebuild it")
	}
	if a.base, err = strconv.ParseInt(string(raw), 10, 64); err != nil || a.base < 1 || a.base > a.archived {
		return fmt.Errorf("towerprune: damaged archive base %q", raw)
	}
	chain, err := a.db.Get([]byte(chainKey))
	if err != nil {
		return err
	}
	if len(chain) == 0 {
		return errors.New("towerprune: archive has records but no chain ID; rebuild it")
	}
	a.chainID = string(chain)
	last, err := a.get(a.archived)
	if err != nil {
		return err
	}
	header, err := last.header()
	if err != nil {
		return err
	}
	if header.ChainID != a.chainID {
		return fmt.Errorf("towerprune: archived block %d is of chain %q, archive is %q", a.archived, header.ChainID, a.chainID)
	}
	a.lastHash = header.Hash()
	return nil
}

// header decodes the block's header for its chain ID, LastBlockID and hash.
// VerifyAgainstHeader has checked the block against it; the header's own
// fields are not validated here, as Hash does not need them to be.
func (p *PrunedBlock) header() (*types.Header, error) {
	var ph cmtproto.Header
	if err := ph.Unmarshal(p.HeaderProto); err != nil {
		return nil, fmt.Errorf("towerprune: header: %w", err)
	}
	last, err := types.BlockIDFromProto(&ph.LastBlockId)
	if err != nil {
		return nil, fmt.Errorf("towerprune: header last block id: %w", err)
	}
	return &types.Header{
		Version:            ph.Version,
		ChainID:            ph.ChainID,
		Height:             ph.Height,
		Time:               ph.Time,
		LastBlockID:        *last,
		LastCommitHash:     ph.LastCommitHash,
		DataHash:           ph.DataHash,
		ValidatorsHash:     ph.ValidatorsHash,
		NextValidatorsHash: ph.NextValidatorsHash,
		ConsensusHash:      ph.ConsensusHash,
		AppHash:            ph.AppHash,
		LastResultsHash:    ph.LastResultsHash,
		EvidenceHash:       ph.EvidenceHash,
		ProposerAddress:    ph.ProposerAddress,
	}, nil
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

// Base returns the lowest archived height, or 0 when empty.
func (a *Archive) Base() int64 {
	a.mtx.RLock()
	defer a.mtx.RUnlock()
	return a.base
}

// ChainID returns the chain the archive holds, or "" when empty.
func (a *Archive) ChainID() string {
	a.mtx.RLock()
	defer a.mtx.RUnlock()
	return a.chainID
}

// HeaderHash returns the header hash of the archived block at height.
func (a *Archive) HeaderHash(height int64) ([]byte, error) {
	p, err := a.Get(height)
	if err != nil {
		return nil, err
	}
	header, err := p.header()
	if err != nil {
		return nil, err
	}
	return header.Hash(), nil
}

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
// leaf_hashes and none under drop_commits, be of the archive's chain, and
// name the archived block before it as its LastBlockID. The first Put
// records the base and the chain ID, which must not be empty.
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
	header, err := p.header()
	if err != nil {
		return err
	}
	// A header without a validators hash has no hash, and could not be
	// linked to.
	hash := header.Hash()
	if len(hash) != tmhash.Size {
		return fmt.Errorf("towerprune: block %d has no header hash", p.Height)
	}
	batch := a.db.NewBatch()
	defer batch.Close()
	if a.archived == 0 {
		if header.ChainID == "" {
			return errors.New("towerprune: block has no chain ID")
		}
		if err = batch.Set([]byte(baseKey), []byte(strconv.FormatInt(p.Height, 10))); err != nil {
			return err
		}
		if err = batch.Set([]byte(chainKey), []byte(header.ChainID)); err != nil {
			return err
		}
	} else {
		if header.ChainID != a.chainID {
			return fmt.Errorf("towerprune: block %d is of chain %q, archive is %q", p.Height, header.ChainID, a.chainID)
		}
		if !bytes.Equal(header.LastBlockID.Hash, a.lastHash) {
			return fmt.Errorf("towerprune: block %d does not follow archived block %d", p.Height, a.archived)
		}
	}
	if err = batch.Set(blockKey(p.Height), record); err != nil {
		return err
	}
	if err = batch.Set([]byte(archivedKey), []byte(strconv.FormatInt(p.Height, 10))); err != nil {
		return err
	}
	if err = batch.WriteSync(); err != nil {
		return err
	}
	if a.archived == 0 {
		a.base, a.chainID = p.Height, header.ChainID
	}
	a.archived, a.lastHash = p.Height, hash
	return nil
}

// Get returns the pruned block at height, or ErrNotFound.
func (a *Archive) Get(height int64) (*PrunedBlock, error) {
	a.mtx.RLock()
	defer a.mtx.RUnlock()
	return a.get(height)
}

func (a *Archive) get(height int64) (*PrunedBlock, error) {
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
