package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/binary"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"dytallix.local/consensus/cometbft/internal/tower"
	"dytallix.local/consensus/cometbft/internal/towerlight"
	"dytallix.local/consensus/cometbft/internal/towerprune"
	circl "github.com/cloudflare/circl/sign/mldsa/mldsa65"
	dbm "github.com/cometbft/cometbft-db"
	cfg "github.com/cometbft/cometbft/config"
	"github.com/cometbft/cometbft/crypto/tmhash"
	cmtversion "github.com/cometbft/cometbft/proto/tendermint/version"
	"github.com/cometbft/cometbft/types"
	"github.com/cometbft/cometbft/version"
)

const exportChain = "tower-export-test"

type key struct {
	pub  []byte
	priv *circl.PrivateKey
	id   [32]byte
}

func newKey(t *testing.T) key {
	t.Helper()
	pk, sk, err := circl.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	pub, _ := pk.MarshalBinary()
	return key{pub: pub, priv: sk, id: tower.KeyID(pub)}
}

func (k key) sign(t *testing.T, msg []byte) []byte {
	t.Helper()
	sig := make([]byte, circl.SignatureSize)
	if err := circl.SignTo(k.priv, msg, nil, false, sig); err != nil {
		t.Fatal(err)
	}
	return sig
}

func (k key) certify(t *testing.T, epoch uint64, b *types.Block) []byte {
	t.Helper()
	c := tower.Certificate{Version: 1, Epoch: epoch, Height: uint64(b.Height), KeyID: k.id}
	copy(c.BlockHash[:], b.Header.Hash())
	msg, err := tower.CertificateMessage(exportChain, c)
	if err != nil {
		t.Fatal(err)
	}
	out := []byte{1}
	out = binary.BigEndian.AppendUint64(out, c.Epoch)
	out = binary.BigEndian.AppendUint64(out, c.Height)
	out = append(append(append(out, c.BlockHash[:]...), c.Digest[:]...), c.KeyID[:]...)
	return append(out, k.sign(t, msg)...)
}

func (k key) rotate(t *testing.T, next key, effective uint64) []byte {
	t.Helper()
	r := tower.Rotation{Version: 1, EffectiveEpoch: effective, NewKey: next.pub, SignerKeyID: k.id}
	msg, err := tower.RotationMessage(exportChain, r)
	if err != nil {
		t.Fatal(err)
	}
	out := binary.BigEndian.AppendUint64([]byte{1}, effective)
	out = append(append(out, next.pub...), k.id[:]...)
	return append(out, k.sign(t, msg)...)
}

// blocks builds a linked chain 1..n. Without a last commit Block.Hash is nil,
// so blocks are identified by their header hashes.
func blocks(n int64) map[int64]*types.Block {
	out := make(map[int64]*types.Block)
	var prev types.BlockID
	for h := int64(1); h <= n; h++ {
		b := types.MakeBlock(h, []types.Tx{types.Tx(fmt.Sprintf("tx%d", h))}, nil, nil)
		b.Version = cmtversion.Consensus{Block: version.BlockProtocol}
		b.ChainID, b.Time, b.LastBlockID = exportChain, time.Unix(1_790_000_000+h, 0), prev
		b.ValidatorsHash, b.NextValidatorsHash = tmhash.Sum([]byte("vals")), tmhash.Sum([]byte("vals"))
		b.ProposerAddress = make([]byte, 20)
		out[h] = b
		prev = types.BlockID{Hash: b.Header.Hash(), PartSetHeader: types.PartSetHeader{Total: 1, Hash: tmhash.Sum(nil)}}
	}
	return out
}

// fakeChain serves the tower queries from maps.
type fakeChain struct {
	status       towerStatus
	certificates map[uint64][]byte
	rotations    map[[32]byte][]byte
}

func (f *fakeChain) towerStatus(context.Context) (*towerStatus, error) { return &f.status, nil }
func (f *fakeChain) towerCertificate(_ context.Context, epoch uint64) ([]byte, error) {
	return f.certificates[epoch], nil
}
func (f *fakeChain) towerRotation(_ context.Context, id [32]byte) ([]byte, error) {
	return f.rotations[id], nil
}

type fakeBlockStore map[int64]*types.Block

func (s fakeBlockStore) LoadBlockMeta(h int64) *types.BlockMeta {
	if b, ok := s[h]; ok {
		return &types.BlockMeta{Header: b.Header}
	}
	return nil
}

// towerScenario: epoch length 4; genesis key A certifies epoch 1 (block 4);
// A rotates to B from epoch 2; B certifies epochs 2 and 3 (blocks 8, 12).
// Blocks 1..5 are pruned into a drop_commits archive.
func towerScenario(t *testing.T) (key, key, map[int64]*types.Block, *fakeChain, headerReader) {
	t.Helper()
	a, b := newKey(t), newKey(t)
	chain := blocks(12)
	last := uint64(3)
	fake := &fakeChain{
		status:       towerStatus{EpochLength: 4, LastCertifiedEpoch: &last, CertifiedHeight: 12},
		certificates: map[uint64][]byte{1: a.certify(t, 1, chain[4]), 2: b.certify(t, 2, chain[8]), 3: b.certify(t, 3, chain[12])},
		rotations:    map[[32]byte][]byte{b.id: a.rotate(t, b, 2)},
	}
	archive, err := towerprune.OpenArchive(dbm.NewMemDB(), towerprune.ModeDropCommits)
	if err != nil {
		t.Fatal(err)
	}
	store := fakeBlockStore{}
	for h := int64(1); h <= 12; h++ {
		if h <= 5 {
			p, err := towerprune.BuildPrunedBlock(chain[h], towerprune.ModeDropCommits)
			if err != nil {
				t.Fatal(err)
			}
			if err = archive.Put(p); err != nil {
				t.Fatal(err)
			}
		} else {
			store[h] = chain[h]
		}
	}
	return a, b, chain, fake, storeHeaders{blocks: store, archive: archive}
}

func TestTowerExportBuildsAVerifiableBundle(t *testing.T) {
	a, _, chain, fake, headers := towerScenario(t)
	bundle, err := exportTower(context.Background(), fake, headers, exportChain, a.pub, 2, 6)
	if err != nil {
		t.Fatal(err)
	}
	if bundle.EpochLength != 4 {
		t.Fatalf("bundle epoch length %d", bundle.EpochLength)
	}
	if len(bundle.Certificates) != 2 || len(bundle.Rotations) != 1 || len(bundle.Headers) != 7 || len(bundle.Reanchors) != 0 {
		t.Fatalf("bundle: %d certificates, %d rotations, %d headers", len(bundle.Certificates), len(bundle.Rotations), len(bundle.Headers))
	}
	for h := int64(2); h <= 8; h++ {
		got, err := towerlight.VerifyHeaderWith(bundle, nil, h, towerlight.Options{TrustingPeriod: time.Hour, EpochLength: 4, ChainID: exportChain, TrustEffectiveEpoch: new(uint64)})
		if err != nil {
			t.Fatalf("height %d: %v", h, err)
		}
		if !bytes.Equal(got.Hash(), chain[h].Header.Hash()) {
			t.Fatalf("height %d: wrong header", h)
		}
	}
	// An epoch the chain did not certify is skipped.
	delete(fake.certificates, 2)
	if bundle, err = exportTower(context.Background(), fake, headers, exportChain, a.pub, 2, 6); err != nil {
		t.Fatal(err)
	}
	if len(bundle.Certificates) != 2 || len(bundle.Headers) != 11 {
		t.Fatalf("bundle: %d certificates, %d headers", len(bundle.Certificates), len(bundle.Headers))
	}
}

func TestTowerExportRefuses(t *testing.T) {
	ctx := context.Background()
	a, b, _, fake, headers := towerScenario(t)
	if _, err := exportTower(ctx, fake, headers, exportChain, a.pub, 2, 13); err == nil {
		t.Fatal("exported above the last certificate")
	}
	if _, err := exportTower(ctx, fake, headers, exportChain, b.pub, 2, 6); err == nil {
		t.Fatal("exported with another trust key")
	}
	if _, err := exportTower(ctx, fake, headers, exportChain, a.pub, 6, 2); err == nil {
		t.Fatal("exported a reversed range")
	}
	// B arrived by re-anchor: no rotation introduces it.
	fake.rotations = nil
	if _, err := exportTower(ctx, fake, headers, exportChain, a.pub, 2, 6); err == nil || !strings.Contains(err.Error(), "re-anchor") {
		t.Fatalf("re-anchored key: %v", err)
	}
	// A header neither stored nor archived.
	_, _, _, fake, _ = towerScenario(t)
	if _, err := exportTower(ctx, fake, storeHeaders{blocks: fakeBlockStore{}}, exportChain, a.pub, 2, 6); err == nil {
		t.Fatal("exported without headers")
	}
	// Nothing certified yet.
	fake.status.LastCertifiedEpoch = nil
	if _, err := exportTower(ctx, fake, headers, exportChain, a.pub, 2, 6); err == nil {
		t.Fatal("exported before any certificate")
	}
}

func TestStoreHeadersReadsTheArchiveBelowTheStore(t *testing.T) {
	_, _, chain, _, headers := towerScenario(t)
	for h := int64(1); h <= 12; h++ {
		got, err := headers.header(h)
		if err != nil {
			t.Fatalf("height %d: %v", h, err)
		}
		if !bytes.Equal(got.Hash(), chain[h].Header.Hash()) {
			t.Fatalf("height %d: wrong header", h)
		}
	}
	if _, err := headers.header(13); err == nil {
		t.Fatal("read a header nobody holds")
	}
	if _, err := (storeHeaders{blocks: fakeBlockStore{}}).header(3); err == nil {
		t.Fatal("read a pruned header without an archive")
	}
}

func TestTowerExportArguments(t *testing.T) {
	out := filepath.Join(t.TempDir(), "bundle.json")
	key := strings.Repeat("ab", 1952)
	for _, args := range [][]string{
		{"--tower", "--home", "/h", "--from", "1", "--to", "3", "--out", out, "--trust-key", key},
		{"--tower", "--home", "/h", "--rpc", "http://127.0.0.1:1", "--from", "1", "--to", "3", "--trust-key", key},
		{"--tower", "--home", "/h", "--rpc", "http://127.0.0.1:1", "--from", "1", "--to", "3", "--out", "relative.json", "--trust-key", key},
		{"--tower", "--home", "/h", "--rpc", "http://127.0.0.1:1", "--from", "1", "--to", "3", "--out", out},
		{"--tower", "--home", "/h", "--rpc", "http://127.0.0.1:1", "--from", "1", "--to", "3", "--out", out, "--trust-key", "abcd"},
		{"--tower", "--home", "/h", "--rpc", "http://example.com:1", "--from", "1", "--to", "3", "--out", out, "--trust-key", key},
		{"--tower", "--home", "/h", "--rpc", "http://127.0.0.1:1", "--from", "1", "--to", "3", "--out", out, "--trust-key", key, "--output", "/x"},
		{"--home", "/h", "--from", "1", "--to", "3", "--output", filepath.Join(t.TempDir(), "new"), "--rpc", "http://127.0.0.1:1"},
		{"--tower", "--home", "/missing", "--rpc", "http://127.0.0.1:1", "--from", "1", "--to", "3", "--out", out, "--trust-key", key},
	} {
		if err := run(args); err == nil {
			t.Fatal("accepted", args)
		}
	}
	// An existing output is never overwritten.
	existing := filepath.Join(t.TempDir(), "bundle.json")
	if err := writeNew(existing, []byte("x")); err != nil {
		t.Fatal(err)
	}
	if err := run([]string{"--tower", "--home", "/missing", "--rpc", "http://127.0.0.1:1", "--from", "1", "--to", "3", "--out", existing, "--trust-key", key}); err == nil || !errors.Is(err, errOutputExists) {
		t.Fatalf("existing output: %v", err)
	}
}

func TestOpenArchiveCreatesNothing(t *testing.T) {
	config := cfg.DefaultConfig()
	config.SetRoot(t.TempDir())
	archive, closeArchive, err := openArchive(config)
	if err != nil || archive != nil {
		t.Fatalf("archive %v, %v", archive, err)
	}
	closeArchive()
	if _, err = os.Stat(filepath.Join(config.DBDir(), "tower_archive.db")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("an archive was created: %v", err)
	}
	// The engine's archive, opened as the engine opens it.
	db, err := dbm.NewDB("tower_archive", dbm.BackendType(config.DBBackend), config.DBDir())
	if err != nil {
		t.Fatal(err)
	}
	if _, err = towerprune.OpenArchive(db, towerprune.ModeLeafHashes); err != nil {
		t.Fatal(err)
	}
	db.Close()
	archive, closeArchive, err = openArchive(config)
	if err != nil {
		t.Fatal(err)
	}
	defer closeArchive()
	if archive.Mode() != towerprune.ModeLeafHashes {
		t.Fatalf("mode %s", archive.Mode())
	}
}
