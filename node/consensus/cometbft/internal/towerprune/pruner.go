package towerprune

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"sort"
	"time"

	"github.com/cometbft/cometbft/libs/log"
	sm "github.com/cometbft/cometbft/state"
	"github.com/cometbft/cometbft/store"
)

// StatusPath is the application's tower status query.
const StatusPath = "/tower/status"

// Pruner archives the block store's blocks below the tower window, then
// deletes them from the block store. It must be the only thing that prunes the
// block store (the application keeps block_history archive, so its retain
// height is 0): a height is deleted only once it, and every height below it,
// is archived.
type Pruner struct {
	Store *store.BlockStore
	State sm.Store
	// Query answers an application query at the latest height with the
	// response's value, or an error for a non-zero response code.
	Query   func(ctx context.Context, path string) ([]byte, error)
	Archive *Archive
	// Window is how many blocks below the certified height stay in full.
	Window int64
	Logger log.Logger
}

// status is what the pruner reads from /tower/status. The evidence horizon is
// two ages counted from an offence: evidence stays acceptable until both have
// elapsed. Either is null on a chain with no lifecycle section.
type status struct {
	CertifiedHeight *uint64 `json:"certified_height"`
	// Frozen stops new certificates, not pruning: heights already certified
	// stay prunable.
	Frozen                 bool    `json:"frozen"`
	EvidenceHorizonBlocks  *uint64 `json:"evidence_horizon_blocks"`
	EvidenceHorizonSeconds *uint64 `json:"evidence_horizon_seconds"`
}

// horizon is a status checked against the window.
type horizon struct {
	certified int64
	blocks    int64
	seconds   time.Duration
}

// readStatus queries the status and checks it, and the window, before anything
// is archived or pruned. Ruling R17: no horizon means no pruning.
func (p *Pruner) readStatus(ctx context.Context) (horizon, error) {
	raw, err := p.Query(ctx, StatusPath)
	if err != nil {
		return horizon{}, fmt.Errorf("towerprune: %s: %w", StatusPath, err)
	}
	var s status
	if err = json.Unmarshal(raw, &s); err != nil {
		return horizon{}, fmt.Errorf("towerprune: %s: %w", StatusPath, err)
	}
	if s.CertifiedHeight == nil || *s.CertifiedHeight > math.MaxInt64 {
		return horizon{}, fmt.Errorf("towerprune: %s: missing or out of range certified height", StatusPath)
	}
	if s.EvidenceHorizonBlocks == nil || s.EvidenceHorizonSeconds == nil {
		return horizon{}, errors.New("towerprune: evidence horizon unavailable: the chain reports no evidence limits, so nothing is pruned")
	}
	if *s.EvidenceHorizonBlocks > math.MaxInt64 || *s.EvidenceHorizonSeconds > math.MaxInt64/uint64(time.Second) {
		return horizon{}, fmt.Errorf("towerprune: %s: evidence horizon out of range", StatusPath)
	}
	h := horizon{
		certified: int64(*s.CertifiedHeight),
		blocks:    int64(*s.EvidenceHorizonBlocks),
		seconds:   time.Duration(*s.EvidenceHorizonSeconds) * time.Second,
	}
	if p.Window <= 0 || p.Window < h.blocks {
		return horizon{}, fmt.Errorf("towerprune: signature window %d blocks is below the evidence horizon of %d blocks",
			p.Window, h.blocks)
	}
	return h, nil
}

// CheckWindow checks that the chain reports its evidence horizon and that the
// window is at least its block age.
func (p *Pruner) CheckWindow(ctx context.Context) error {
	_, err := p.readStatus(ctx)
	return err
}

// Step archives and prunes up to the current target and returns the block
// store's base. The target is the certified height less the window, lowered
// so that every pruned block is past both evidence ages: at least the block
// horizon below the head, and no newer than the head's time less the time
// horizon. A target at or below the base does nothing.
func (p *Pruner) Step(ctx context.Context) (int64, error) {
	h, err := p.readStatus(ctx)
	if err != nil {
		return p.Store.Base(), err
	}
	base, head := p.Store.Base(), p.Store.Height()
	if head == 0 {
		return base, nil
	}
	target := min(h.certified-p.Window, head-h.blocks)
	if target <= base {
		return base, nil
	}
	if target, err = p.timeCap(base, head, target, h.seconds); err != nil {
		return base, err
	}
	if target <= base {
		return base, nil
	}
	if err = p.archiveUpTo(ctx, target); err != nil {
		return p.Store.Base(), err
	}
	if archived := p.Archive.ArchivedHeight(); archived < target-1 {
		return p.Store.Base(), fmt.Errorf("towerprune: archived to %d, cannot prune to %d", archived, target)
	}
	state, err := p.State.Load()
	if err != nil {
		return p.Store.Base(), err
	}
	if state.IsEmpty() {
		return p.Store.Base(), errors.New("towerprune: no consensus state to prune with")
	}
	if err = p.checkArchiveHolds(state.ChainID, target); err != nil {
		return p.Store.Base(), err
	}
	pruned, retained, err := p.Store.PruneBlocks(target, state)
	if err != nil {
		return p.Store.Base(), err
	}
	p.Logger.Info("pruned tower-archived blocks", "pruned", pruned, "base", p.Store.Base(),
		"archived", p.Archive.ArchivedHeight(), "evidence_retained_from", retained)
	return p.Store.Base(), nil
}

// timeCap lowers target to the newest height in [base, target] whose header
// time is at most the head's time less age; heights below it are older. Header
// times strictly increase (a consensus rule), so the search is binary. It
// returns base when no block is old enough, which prunes nothing.
//
// A crash inside PruneBlocks can leave headers deleted at and above the base.
// Such a height is archived, and was deleted below a target an earlier step
// found old enough, so it is older than the cutoff now. A missing header above
// the archive is an error.
func (p *Pruner) timeCap(base, head, target int64, age time.Duration) (int64, error) {
	latest := p.Store.LoadBlockMeta(head)
	if latest == nil {
		return 0, fmt.Errorf("towerprune: no block meta at the head %d", head)
	}
	cutoff := latest.Header.Time.Add(-age)
	archived := p.Archive.ArchivedHeight()
	var missing int64
	// The first offset whose block is newer than the cutoff.
	newer := sort.Search(int(target-base+1), func(i int) bool {
		height := base + int64(i)
		meta := p.Store.LoadBlockMeta(height)
		if meta == nil {
			if height > archived {
				missing = height
				return true
			}
			return false
		}
		return meta.Header.Time.After(cutoff)
	})
	if missing != 0 {
		return 0, fmt.Errorf("towerprune: no block meta at %d", missing)
	}
	if newer == 0 {
		return base, nil
	}
	return base + int64(newer) - 1, nil
}

// checkArchiveHolds refuses to prune below target unless the archive holds
// exactly the block store's blocks there (Ruling R32): the same chain, a base
// at or below the block store's, and the same block at the highest height
// below target the block store still has. Archived blocks link by hash, so
// that one match covers every height below it.
func (p *Pruner) checkArchiveHolds(chainID string, target int64) error {
	if got := p.Archive.ChainID(); got != chainID {
		return fmt.Errorf("towerprune: archive holds chain %q, the node runs %q", got, chainID)
	}
	base := p.Store.Base()
	if archiveBase := p.Archive.Base(); archiveBase < 1 || archiveBase > base {
		return fmt.Errorf("towerprune: archive starts at %d, above the block store's base %d", archiveBase, base)
	}
	// A crash inside PruneBlocks can leave metas deleted at and above the
	// base; those heights were archived before anything was deleted.
	for height := target - 1; height >= base; height-- {
		meta := p.Store.LoadBlockMeta(height)
		if meta == nil {
			continue
		}
		archived, err := p.Archive.HeaderHash(height)
		if err != nil {
			return err
		}
		if !bytes.Equal(archived, meta.BlockID.Hash) {
			return fmt.Errorf("towerprune: archived block %d is not the block store's", height)
		}
		return nil
	}
	return nil
}

// archiveUpTo archives every height below target that the archive lacks,
// from max(base, archived+1); an empty archive starts at the block store's
// base. Each record is written durably before the next is read.
func (p *Pruner) archiveUpTo(ctx context.Context, target int64) error {
	from := p.Store.Base()
	if archived := p.Archive.ArchivedHeight(); archived != 0 {
		if archived+1 < from {
			return fmt.Errorf("towerprune: archive ends at %d but the block store starts at %d", archived, from)
		}
		from = archived + 1
	}
	if from < 1 {
		return fmt.Errorf("towerprune: block store base %d", from)
	}
	mode := p.Archive.Mode()
	for height := from; height < target; height++ {
		if err := ctx.Err(); err != nil {
			return err
		}
		block := p.Store.LoadBlock(height)
		if block == nil {
			return fmt.Errorf("towerprune: no block at %d to archive", height)
		}
		record, err := BuildPrunedBlock(block, mode)
		if err != nil {
			return fmt.Errorf("towerprune: height %d: %w", height, err)
		}
		if err = p.Archive.Put(record); err != nil {
			return err
		}
	}
	return nil
}

// Run steps every interval until ctx is done, logging failures; a failed step
// prunes nothing beyond what it archived and is retried at the next tick.
func (p *Pruner) Run(ctx context.Context, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		if _, err := p.Step(ctx); err != nil && ctx.Err() == nil {
			p.Logger.Error("tower signature pruning step failed", "err", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}
