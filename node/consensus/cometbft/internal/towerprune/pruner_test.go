package towerprune

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"

	dbm "github.com/cometbft/cometbft-db"
	"github.com/cometbft/cometbft/crypto/mldsa65"
	"github.com/cometbft/cometbft/crypto/tmhash"
	"github.com/cometbft/cometbft/libs/log"
	sm "github.com/cometbft/cometbft/state"
	"github.com/cometbft/cometbft/store"
	"github.com/cometbft/cometbft/types"
)

const chainHeight = 120

// genesisTime is block 1's time; block h is h-1 seconds later.
var genesisTime = time.Date(2026, 11, 6, 0, 0, 0, 0, time.UTC)

func blockTime(h int64) time.Time { return genesisTime.Add(time.Duration(h-1) * time.Second) }

// fakeCommit is a commit to id at height by one validator. The signature is
// random bytes of the ML-DSA-65 size: nothing here verifies it.
func fakeCommit(height int64, id types.BlockID, at time.Time) (*types.Commit, error) {
	sig := make([]byte, 3309)
	if _, err := rand.Read(sig); err != nil {
		return nil, err
	}
	return &types.Commit{
		Height:  height,
		BlockID: id,
		Signatures: []types.CommitSig{{
			BlockIDFlag:      types.BlockIDFlagCommit,
			ValidatorAddress: tmhash.SumTruncated([]byte("validator")),
			Timestamp:        at,
			Signature:        sig,
		}},
	}, nil
}

// fixture is an in-memory block store with heights 1..n, block h at
// blockTime(h), a state saved at the head and a fake status query.
type fixture struct {
	blocks *store.BlockStore
	// blockDB is the block store's database.
	blockDB dbm.DB
	states  sm.Store
	db      dbm.DB
	status  *fakeStatus
	// The head's seen commit and ID, which the next block builds on.
	last   *types.Commit
	lastID types.BlockID
	// salt, when set, is one more transaction in every block, so two
	// fixtures hold different blocks at the same heights.
	salt types.Tx
}

// extend saves blocks up to height to, as consensus does.
func (f *fixture) extend(to int64) error {
	proposer := tmhash.SumTruncated([]byte("validator"))
	for h := f.blocks.Height() + 1; h <= to; h++ {
		block := txs(2)
		if f.salt != nil {
			block = append(block, f.salt)
		}
		b := types.MakeBlock(h, block, f.last, nil)
		b.ChainID = testChain
		b.ValidatorsHash = testValidatorsHash
		b.Time = blockTime(h)
		b.LastBlockID = f.lastID
		b.ProposerAddress = proposer
		parts, err := b.MakePartSet(types.BlockPartSizeBytes)
		if err != nil {
			return err
		}
		id := types.BlockID{Hash: b.Hash(), PartSetHeader: parts.Header()}
		seen, err := fakeCommit(h, id, b.Time.Add(time.Second/2))
		if err != nil {
			return err
		}
		f.blocks.SaveBlock(b, parts, seen)
		f.last, f.lastID = seen, id
	}
	return nil
}

func newFixture(t *testing.T, n int64) *fixture {
	t.Helper()
	return newSaltedFixture(t, n, nil)
}

func newSaltedFixture(t *testing.T, n int64, salt types.Tx) *fixture {
	t.Helper()
	blockDB := dbm.NewMemDB()
	f := &fixture{
		blocks:  store.NewBlockStore(blockDB),
		blockDB: blockDB,
		db:      dbm.NewMemDB(),
		last:    &types.Commit{},
		salt:    salt,
	}
	if err := f.extend(n); err != nil {
		t.Fatal(err)
	}
	key, err := mldsa65.GenPrivKey()
	if err != nil {
		t.Fatal(err)
	}
	params := types.DefaultConsensusParams()
	params.Validator.PubKeyTypes = []string{mldsa65.KeyType}
	// Short evidence limits, so PruneBlocks drops headers and commits too.
	params.Evidence.MaxAgeNumBlocks = 2
	params.Evidence.MaxAgeDuration = time.Second
	state, err := sm.MakeGenesisState(&types.GenesisDoc{
		ChainID:         testChain,
		GenesisTime:     genesisTime,
		InitialHeight:   1,
		ConsensusParams: params,
		Validators:      []types.GenesisValidator{{PubKey: key.PubKey(), Power: 10}},
	})
	if err != nil {
		t.Fatal(err)
	}
	state.LastBlockHeight = n
	state.LastBlockTime = blockTime(n)
	state.LastValidators = state.Validators.Copy()
	states := sm.NewStore(dbm.NewMemDB(), sm.StoreOptions{})
	if err = states.Save(state); err != nil {
		t.Fatal(err)
	}
	ten := uint64(10)
	f.states = states
	f.status = &fakeStatus{body: map[string]any{
		"certified_height":         uint64(0),
		"last_certified_epoch":     nil,
		"frozen":                   false,
		"key_id_hex":               strings.Repeat("ab", 32),
		"epoch_length":             uint64(10),
		"evidence_horizon_blocks":  ten,
		"evidence_horizon_seconds": ten,
	}}
	return f
}

// fakeStatus answers /tower/status with body.
type fakeStatus struct {
	mtx   sync.Mutex
	body  map[string]any
	reads int
}

func (f *fakeStatus) set(key string, value any) {
	f.mtx.Lock()
	defer f.mtx.Unlock()
	f.body[key] = value
}

func (f *fakeStatus) query(_ context.Context, path string) ([]byte, error) {
	f.mtx.Lock()
	defer f.mtx.Unlock()
	if path != StatusPath {
		return nil, &json.UnsupportedValueError{Str: path}
	}
	f.reads++
	return json.Marshal(f.body)
}

func (f *fixture) pruner(t *testing.T, mode Mode, window int64) *Pruner {
	t.Helper()
	archive, err := OpenArchive(f.db, mode)
	if err != nil {
		t.Fatal(err)
	}
	return &Pruner{
		Store:   f.blocks,
		State:   f.states,
		Query:   f.status.query,
		Archive: archive,
		Window:  window,
		Logger:  log.NewNopLogger(),
	}
}

func step(t *testing.T, p *Pruner) int64 {
	t.Helper()
	base, err := p.Step(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if base != p.Store.Base() {
		t.Fatalf("Step returned %d, base is %d", base, p.Store.Base())
	}
	return base
}

// checkArchived checks heights from..to are archived, each verifying against
// its own header, which is the stored block's header.
func checkArchived(t *testing.T, p *Pruner, from, to int64) {
	t.Helper()
	if got := p.Archive.ArchivedHeight(); got != to {
		t.Fatalf("archived height %d, want %d", got, to)
	}
	for h := from; h <= to; h++ {
		record, err := p.Archive.Get(h)
		if err != nil {
			t.Fatalf("height %d: %v", h, err)
		}
		if err = record.VerifyAgainstHeader(); err != nil {
			t.Fatalf("height %d: %v", h, err)
		}
		header := decodeHeader(t, record.HeaderProto)
		if header.Height != h || !header.Time.Equal(blockTime(h)) {
			t.Fatalf("height %d: header %d at %v", h, header.Height, header.Time)
		}
		if (record.LastCommit != nil) != (p.Archive.Mode() == ModeLeafHashes) {
			t.Fatalf("height %d: last commit %v under %s", h, record.LastCommit, p.Archive.Mode())
		}
	}
	if _, err := p.Archive.Get(from - 1); err == nil && from > 1 {
		t.Fatalf("height %d archived", from-1)
	}
}

func TestStepNoopWhenTargetBelowBase(t *testing.T) {
	f := newFixture(t, chainHeight)
	p := f.pruner(t, ModeLeafHashes, 30)
	// certified - window is below the base, then at it.
	for _, certified := range []uint64{0, 20, 31} {
		f.status.set("certified_height", certified)
		if base := step(t, p); base != 1 {
			t.Fatalf("certified %d: base %d", certified, base)
		}
		if p.Archive.ArchivedHeight() != 0 {
			t.Fatalf("certified %d: archived %d", certified, p.Archive.ArchivedHeight())
		}
	}
	// Pruned to 70, a lower certified height leaves everything as it is.
	f.status.set("certified_height", uint64(100))
	if base := step(t, p); base != 70 {
		t.Fatal(base)
	}
	for _, certified := range []uint64{90, 100} {
		f.status.set("certified_height", certified)
		if base := step(t, p); base != 70 || p.Archive.ArchivedHeight() != 69 {
			t.Fatalf("certified %d: base %d archived %d", certified, base, p.Archive.ArchivedHeight())
		}
	}
}

func TestStepArchivesThenPrunes(t *testing.T) {
	for _, mode := range []Mode{ModeLeafHashes, ModeDropCommits} {
		t.Run(string(mode), func(t *testing.T) {
			f := newFixture(t, chainHeight)
			p := f.pruner(t, mode, 30)
			// The archived blocks are the stored ones.
			originals := map[int64]*PrunedBlock{}
			for h := int64(1); h < 70; h++ {
				originals[h] = mustBuild(t, f.blocks.LoadBlock(h), mode)
			}
			f.status.set("certified_height", uint64(100))
			if base := step(t, p); base != 70 {
				t.Fatalf("base %d", base)
			}
			checkArchived(t, p, 1, 69)
			for h, want := range originals {
				got, err := p.Archive.Get(h)
				if err != nil {
					t.Fatal(err)
				}
				wantJSON, _ := json.Marshal(want)
				gotJSON, _ := json.Marshal(got)
				if !bytes.Equal(wantJSON, gotJSON) {
					t.Fatalf("height %d: archived record differs from the stored block", h)
				}
			}
			for h := int64(1); h < 70; h++ {
				if f.blocks.LoadBlock(h) != nil {
					t.Fatalf("height %d still in the block store", h)
				}
			}
			for h := int64(70); h <= chainHeight; h++ {
				if f.blocks.LoadBlock(h) == nil {
					t.Fatalf("height %d pruned", h)
				}
			}
		})
	}
}

// Review Focus 4: a certified height that jumps in one status read leaves no
// gap in the archive.
func TestStepCertifiedJump(t *testing.T) {
	f := newFixture(t, chainHeight)
	p := f.pruner(t, ModeLeafHashes, 30)
	f.status.set("certified_height", uint64(50))
	if base := step(t, p); base != 20 {
		t.Fatal(base)
	}
	checkArchived(t, p, 1, 19)
	f.status.set("certified_height", uint64(110))
	if base := step(t, p); base != 80 {
		t.Fatal(base)
	}
	checkArchived(t, p, 1, 79)
}

func TestStepRespectsTimeHorizon(t *testing.T) {
	f := newFixture(t, chainHeight)
	p := f.pruner(t, ModeLeafHashes, 30)
	f.status.set("certified_height", uint64(100))
	// Height 60 is 60 s older than the head; a 65 s horizon covers it. Block 55
	// is the newest exactly 65 s old.
	f.status.set("evidence_horizon_seconds", uint64(65))
	base := step(t, p)
	if base > 60 || base != 55 {
		t.Fatalf("base %d", base)
	}
	checkArchived(t, p, 1, 54)
	if f.blocks.LoadBlock(60) == nil || f.blocks.LoadBlock(55) == nil {
		t.Fatal("pruned inside the time horizon")
	}
	// A horizon longer than the chain's age prunes nothing more.
	f.status.set("evidence_horizon_seconds", uint64(10_000))
	f.status.set("certified_height", uint64(110))
	if base = step(t, p); base != 55 || p.Archive.ArchivedHeight() != 54 {
		t.Fatalf("base %d archived %d", base, p.Archive.ArchivedHeight())
	}
}

// Review Focus 5: a crash after archiving and before pruning resumes with no
// error and the same records.
func TestResumeAfterCrashBetweenArchiveAndPrune(t *testing.T) {
	f := newFixture(t, chainHeight)
	p := f.pruner(t, ModeLeafHashes, 30)
	if err := p.archiveUpTo(context.Background(), 70); err != nil {
		t.Fatal(err)
	}
	if p.Archive.ArchivedHeight() != 69 || f.blocks.Base() != 1 {
		t.Fatal(p.Archive.ArchivedHeight(), f.blocks.Base())
	}
	before := map[int64][]byte{}
	for h := int64(1); h <= 69; h++ {
		raw, err := f.db.Get(blockKey(h))
		if err != nil || raw == nil {
			t.Fatalf("height %d: %v", h, err)
		}
		before[h] = raw
	}
	// The restarted engine reopens the archive.
	p = f.pruner(t, ModeLeafHashes, 30)
	f.status.set("certified_height", uint64(100))
	if base := step(t, p); base != 70 {
		t.Fatal(base)
	}
	checkArchived(t, p, 1, 69)
	for h, want := range before {
		raw, err := f.db.Get(blockKey(h))
		if err != nil || !bytes.Equal(raw, want) {
			t.Fatalf("height %d: record changed (%v)", h, err)
		}
	}
	if f.blocks.LoadBlock(69) != nil || f.blocks.LoadBlock(70) == nil {
		t.Fatal("wrong heights pruned")
	}
}

// A crash inside PruneBlocks, which writes its deletions in batches of 1,000
// heights, can leave the base at a height whose header is already deleted.
// Those heights are all archived, and the next step finishes the prune.
func TestResumeAfterCrashInsidePrune(t *testing.T) {
	f := newFixture(t, chainHeight)
	p := f.pruner(t, ModeLeafHashes, 30)
	if err := p.archiveUpTo(context.Background(), 70); err != nil {
		t.Fatal(err)
	}
	// The first batch of a prune to 70 landed; the base did not move.
	for h := int64(1); h <= 40; h++ {
		if err := f.blockDB.Delete([]byte(fmt.Sprintf("H:%d", h))); err != nil {
			t.Fatal(err)
		}
	}
	if f.blocks.Base() != 1 || f.blocks.LoadBlockMeta(35) != nil {
		t.Fatal("crash not simulated")
	}
	p = f.pruner(t, ModeLeafHashes, 30)
	f.status.set("certified_height", uint64(100))
	if base := step(t, p); base != 70 {
		t.Fatal(base)
	}
	checkArchived(t, p, 1, 69)
	// A missing header above the archive is never taken as old.
	f.status.set("certified_height", uint64(110))
	if err := f.blockDB.Delete([]byte("H:75")); err != nil {
		t.Fatal(err)
	}
	if _, err := p.Step(context.Background()); err == nil || f.blocks.Base() != 70 {
		t.Fatalf("stepped over a missing header: %v", err)
	}
}

func TestCheckWindowRejectsShortWindow(t *testing.T) {
	f := newFixture(t, chainHeight)
	ctx := context.Background()
	for _, window := range []int64{-1, 0, 9} {
		if err := f.pruner(t, ModeLeafHashes, window).CheckWindow(ctx); err == nil {
			t.Fatalf("window %d accepted under a 10 block horizon", window)
		}
	}
	for _, window := range []int64{10, 11} {
		if err := f.pruner(t, ModeLeafHashes, window).CheckWindow(ctx); err != nil {
			t.Fatalf("window %d: %v", window, err)
		}
	}
	// A short window never prunes.
	f.status.set("certified_height", uint64(100))
	short := f.pruner(t, ModeLeafHashes, 9)
	if _, err := short.Step(ctx); err == nil || f.blocks.Base() != 1 || short.Archive.ArchivedHeight() != 0 {
		t.Fatalf("short window stepped: %v", err)
	}
}

// Ruling R17: a chain with no evidence horizon is fail-closed.
func TestNullEvidenceHorizonNeverPrunes(t *testing.T) {
	for _, field := range []string{"evidence_horizon_blocks", "evidence_horizon_seconds"} {
		t.Run(field, func(t *testing.T) {
			f := newFixture(t, chainHeight)
			f.status.set("certified_height", uint64(100))
			f.status.set(field, nil)
			p := f.pruner(t, ModeLeafHashes, 30)
			ctx := context.Background()
			if err := p.CheckWindow(ctx); err == nil || !strings.Contains(err.Error(), "evidence horizon unavailable") {
				t.Fatalf("CheckWindow: %v", err)
			}
			if _, err := p.Step(ctx); err == nil || !strings.Contains(err.Error(), "evidence horizon unavailable") {
				t.Fatalf("Step: %v", err)
			}
			if f.blocks.Base() != 1 || p.Archive.ArchivedHeight() != 0 {
				t.Fatal(f.blocks.Base(), p.Archive.ArchivedHeight())
			}
		})
	}
}

func TestStepRefusesAMalformedStatus(t *testing.T) {
	ctx := context.Background()
	for name, edit := range map[string]func(*fakeStatus){
		"no certified height": func(s *fakeStatus) { delete(s.body, "certified_height") },
		"huge certified":      func(s *fakeStatus) { s.set("certified_height", uint64(1)<<63) },
		"huge horizon":        func(s *fakeStatus) { s.set("evidence_horizon_seconds", uint64(1)<<62) },
	} {
		t.Run(name, func(t *testing.T) {
			f := newFixture(t, 10)
			f.status.set("certified_height", uint64(100))
			edit(f.status)
			p := f.pruner(t, ModeLeafHashes, 30)
			if _, err := p.Step(ctx); err == nil || f.blocks.Base() != 1 {
				t.Fatalf("stepped: %v", err)
			}
		})
	}
}

func TestFrozenStatusStillPrunesToCertifiedHeight(t *testing.T) {
	f := newFixture(t, chainHeight)
	p := f.pruner(t, ModeDropCommits, 30)
	f.status.set("certified_height", uint64(100))
	f.status.set("frozen", true)
	if base := step(t, p); base != 70 {
		t.Fatal(base)
	}
	checkArchived(t, p, 1, 69)
}

// The archive must reach the block store's base: a gap is never bridged.
func TestStepRefusesAnArchiveGap(t *testing.T) {
	f := newFixture(t, chainHeight)
	p := f.pruner(t, ModeLeafHashes, 30)
	if err := p.Archive.Put(mustBuild(t, f.blocks.LoadBlock(1), ModeLeafHashes)); err != nil {
		t.Fatal(err)
	}
	state, err := f.states.Load()
	if err != nil {
		t.Fatal(err)
	}
	// Something else pruned to 10 without archiving 2..9.
	if _, _, err = f.blocks.PruneBlocks(10, state); err != nil {
		t.Fatal(err)
	}
	f.status.set("certified_height", uint64(100))
	if _, err = p.Step(context.Background()); err == nil || f.blocks.Base() != 10 {
		t.Fatalf("stepped over a gap: %v", err)
	}
}

// The pruner runs beside consensus saving new blocks; run with -race.
func TestStepAlongsideBlockSaving(t *testing.T) {
	f := newFixture(t, chainHeight)
	p := f.pruner(t, ModeLeafHashes, 30)
	saved := make(chan error, 1)
	go func() { saved <- f.extend(400) }()
	for certified := uint64(40); certified <= 300; certified += 20 {
		f.status.set("certified_height", certified)
		if _, err := p.Step(context.Background()); err != nil {
			t.Fatal(err)
		}
	}
	if err := <-saved; err != nil {
		t.Fatal(err)
	}
	if f.blocks.Height() != 400 {
		t.Fatal(f.blocks.Height())
	}
	// The head time grows as blocks land, so the last steps reach the
	// certified target.
	f.status.set("certified_height", uint64(300))
	if base := step(t, p); base != 270 {
		t.Fatal(base)
	}
	checkArchived(t, p, 1, 269)
	for h := int64(270); h <= 400; h++ {
		if f.blocks.LoadBlock(h) == nil {
			t.Fatalf("height %d missing", h)
		}
	}
}

func TestRunStepsUntilCancelled(t *testing.T) {
	f := newFixture(t, chainHeight)
	p := f.pruner(t, ModeLeafHashes, 30)
	f.status.set("certified_height", uint64(100))
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		defer close(done)
		p.Run(ctx, time.Millisecond)
	}()
	deadline := time.Now().Add(10 * time.Second)
	for f.blocks.Base() != 70 {
		if time.Now().After(deadline) {
			t.Fatal("Run did not prune")
		}
		time.Sleep(time.Millisecond)
	}
	cancel()
	<-done
}
