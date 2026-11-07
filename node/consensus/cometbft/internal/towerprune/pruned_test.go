package towerprune

import (
	"bytes"
	"encoding/json"
	"testing"
	"time"

	dbm "github.com/cometbft/cometbft-db"
	"github.com/cometbft/cometbft/crypto/merkle"
	"github.com/cometbft/cometbft/crypto/mldsa65"
	"github.com/cometbft/cometbft/crypto/tmhash"
	cmtproto "github.com/cometbft/cometbft/proto/tendermint/types"
	"github.com/cometbft/cometbft/types"
)

const testChain = "towerprune-test"

// signedCommit returns a commit for height by n ML-DSA-65 validators.
func signedCommit(t *testing.T, n int, height int64) *types.Commit {
	t.Helper()
	signers := make([]types.PrivValidator, n)
	var validators []*types.Validator
	for i := range signers {
		key, err := mldsa65.GenPrivKey()
		if err != nil {
			t.Fatal(err)
		}
		signers[i] = types.NewMockPVWithParams(key, false, false)
		pub, err := signers[i].GetPubKey()
		if err != nil {
			t.Fatal(err)
		}
		validators = append(validators, types.NewValidator(pub, 10))
	}
	vals := types.NewValidatorSet(validators)
	ordered := make([]types.PrivValidator, len(vals.Validators))
	for _, pv := range signers {
		pub, _ := pv.GetPubKey()
		index, _ := vals.GetByAddress(pub.Address())
		ordered[index] = pv
	}
	id := types.BlockID{
		Hash:          tmhash.Sum([]byte("prior block")),
		PartSetHeader: types.PartSetHeader{Total: 1, Hash: tmhash.Sum([]byte("parts"))},
	}
	voteSet := types.NewVoteSet(testChain, height, 0, cmtproto.PrecommitType, vals)
	extended, err := types.MakeExtCommit(id, height, 0, voteSet, ordered, time.Now(), false)
	if err != nil {
		t.Fatal(err)
	}
	return extended.ToCommit()
}

func txs(n int) []types.Tx {
	out := make([]types.Tx, n)
	for i := range out {
		out[i] = types.Tx([]byte{byte(i), 'x', 'y'})
	}
	return out
}

// withPrior gives b a non-zero LastBlockID, as any block after a chain's first has.
func withPrior(b *types.Block) *types.Block {
	b.LastBlockID = types.BlockID{
		Hash:          tmhash.Sum([]byte("previous block")),
		PartSetHeader: types.PartSetHeader{Total: 1, Hash: tmhash.Sum([]byte("previous parts"))},
	}
	return b
}

// blockAt builds block height h of testChain on top of a commit by n
// validators.
func blockAt(t *testing.T, h int64, n int) *types.Block {
	t.Helper()
	b := withPrior(types.MakeBlock(h, txs(3), signedCommit(t, n, h-1), nil))
	b.ChainID = testChain
	b.ValidatorsHash = testValidatorsHash
	return b
}

// testValidatorsHash stands in for a validator set: a header without one has
// no hash.
var testValidatorsHash = tmhash.Sum([]byte("validators"))

// linkedBlocks builds heights from..to of testChain, each block's
// LastBlockID naming the one before it; a chain's first block has none.
func linkedBlocks(t *testing.T, from, to int64) []*types.Block {
	t.Helper()
	var out []*types.Block
	for h := from; h <= to; h++ {
		var b *types.Block
		if h == 1 {
			b = types.MakeBlock(1, txs(1), nil, nil)
			b.ChainID = testChain
			b.ValidatorsHash = testValidatorsHash
		} else {
			b = blockAt(t, h, 2)
		}
		if len(out) > 0 {
			b.LastBlockID = types.BlockID{Hash: out[len(out)-1].Header.Hash(), PartSetHeader: b.LastBlockID.PartSetHeader}
		}
		out = append(out, b)
	}
	return out
}

func commitLeaves(c *types.Commit) [][]byte {
	out := make([][]byte, len(c.Signatures))
	for i := range c.Signatures {
		out[i], _ = c.Signatures[i].ToProto().Marshal()
	}
	return out
}

func mustBuild(t *testing.T, b *types.Block, mode Mode) *PrunedBlock {
	t.Helper()
	p, err := BuildPrunedBlock(b, mode)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func decodeHeader(t *testing.T, raw []byte) *cmtproto.Header {
	t.Helper()
	var h cmtproto.Header
	if err := h.Unmarshal(raw); err != nil {
		t.Fatal(err)
	}
	return &h
}

func TestParseMode(t *testing.T) {
	for in, want := range map[string]Mode{"off": ModeOff, "leaf_hashes": ModeLeafHashes, "drop_commits": ModeDropCommits} {
		got, err := ParseMode(in)
		if err != nil || got != want {
			t.Fatalf("%q: %q %v", in, got, err)
		}
	}
	for _, in := range []string{"", "Off", "leaf", "drop", "leaf_hashes "} {
		if _, err := ParseMode(in); err == nil {
			t.Fatalf("%q parsed", in)
		}
	}
}

func TestOffIsNotABuildMode(t *testing.T) {
	if _, err := BuildPrunedBlock(blockAt(t, 2, 1), ModeOff); err == nil {
		t.Fatal("built under off")
	}
	if _, err := BuildPrunedBlock(blockAt(t, 2, 1), Mode("bogus")); err == nil {
		t.Fatal("built under an unknown mode")
	}
	if _, err := BuildPrunedBlock(nil, ModeLeafHashes); err == nil {
		t.Fatal("built a nil block")
	}
}

func TestLeafHashesRecomputeLastCommitHash(t *testing.T) {
	for _, n := range []int{1, 4, 16} {
		b := blockAt(t, 5, n)
		p := mustBuild(t, b, ModeLeafHashes)
		if len(p.LastCommit) != n || p.Height != 5 {
			t.Fatalf("n=%d: %d sigs at %d", n, len(p.LastCommit), p.Height)
		}
		root := LastCommitRoot(p.LastCommit)
		if want := merkle.HashFromByteSlices(commitLeaves(b.LastCommit)); !bytes.Equal(root, want) {
			t.Fatalf("n=%d: root %x want %x", n, root, want)
		}
		if !bytes.Equal(root, b.LastCommitHash) {
			t.Fatalf("n=%d: root %x header %x", n, root, b.LastCommitHash)
		}
		if err := p.VerifyAgainstHeader(); err != nil {
			t.Fatalf("n=%d: %v", n, err)
		}
		for i, s := range p.LastCommit {
			cs := b.LastCommit.Signatures[i]
			if s.Flag != uint8(cs.BlockIDFlag) || !bytes.Equal(s.Address, cs.ValidatorAddress) ||
				s.TimestampUnixNano != cs.Timestamp.UnixNano() {
				t.Fatalf("n=%d sig %d: %+v", n, i, s)
			}
		}
	}
}

// Odd sizes exercise the split rule on both sides of a power of two.
func TestLastCommitRootMatchesMerkleForEverySmallSize(t *testing.T) {
	for n := 0; n <= 40; n++ {
		leaves := make([][]byte, n)
		sigs := make([]PrunedCommitSig, n)
		for i := range leaves {
			leaves[i] = bytes.Repeat([]byte{byte(i + 1)}, 7+i)
			sigs[i].LeafHash = [32]byte(merkle.HashFromByteSlices([][]byte{leaves[i]}))
		}
		if got, want := LastCommitRoot(sigs), merkle.HashFromByteSlices(leaves); !bytes.Equal(got, want) {
			t.Fatalf("n=%d: %x want %x", n, got, want)
		}
	}
	if got := LastCommitRoot(nil); !bytes.Equal(got, merkle.HashFromByteSlices(nil)) {
		t.Fatalf("empty root %x", got)
	}
}

func TestAbsentSignatureKeepsItsLeaf(t *testing.T) {
	c := signedCommit(t, 4, 6)
	c.Signatures[2] = types.NewCommitSigAbsent()
	b := withPrior(types.MakeBlock(7, txs(1), c, nil))
	p := mustBuild(t, b, ModeLeafHashes)
	if err := p.VerifyAgainstHeader(); err != nil {
		t.Fatal(err)
	}
	if p.LastCommit[2].Flag != uint8(types.BlockIDFlagAbsent) || len(p.LastCommit[2].Address) != 0 || p.LastCommit[2].TimestampUnixNano != 0 {
		t.Fatalf("%+v", p.LastCommit[2])
	}
}

func TestDropCommitsVerifiesDataAndEvidenceOnly(t *testing.T) {
	b := blockAt(t, 5, 4)
	p := mustBuild(t, b, ModeDropCommits)
	if p.LastCommit != nil {
		t.Fatal("drop_commits kept commit signatures")
	}
	if err := p.VerifyAgainstHeader(); err != nil {
		t.Fatal(err)
	}
	// The commit hash is not checkable: a header with another one still passes.
	h := decodeHeader(t, p.HeaderProto)
	h.LastCommitHash = tmhash.Sum([]byte("anything"))
	p.HeaderProto, _ = h.Marshal()
	if err := p.VerifyAgainstHeader(); err != nil {
		t.Fatal(err)
	}
	// Data and evidence still are.
	h.DataHash = tmhash.Sum([]byte("other data"))
	p.HeaderProto, _ = h.Marshal()
	if err := p.VerifyAgainstHeader(); err == nil {
		t.Fatal("data hash not checked under drop_commits")
	}
}

func TestVerifyDetectsTamperedTx(t *testing.T) {
	for _, mode := range []Mode{ModeLeafHashes, ModeDropCommits} {
		p := mustBuild(t, blockAt(t, 5, 4), mode)
		var data cmtproto.Data
		if err := data.Unmarshal(p.DataProto); err != nil {
			t.Fatal(err)
		}
		data.Txs[1][0] ^= 0xff
		p.DataProto, _ = data.Marshal()
		if err := p.VerifyAgainstHeader(); err == nil {
			t.Fatalf("%s: tampered tx verified", mode)
		}
	}
}

func TestVerifyDetectsTamperedEvidenceHash(t *testing.T) {
	p := mustBuild(t, blockAt(t, 5, 4), ModeLeafHashes)
	h := decodeHeader(t, p.HeaderProto)
	h.EvidenceHash = tmhash.Sum([]byte("other evidence"))
	p.HeaderProto, _ = h.Marshal()
	if err := p.VerifyAgainstHeader(); err == nil {
		t.Fatal("evidence hash not checked")
	}
}

func TestVerifyDetectsTamperedLeafAndCommitList(t *testing.T) {
	good := mustBuild(t, blockAt(t, 5, 4), ModeLeafHashes)
	clone := func() *PrunedBlock {
		c := *good
		c.LastCommit = append([]PrunedCommitSig(nil), good.LastCommit...)
		return &c
	}
	flipped := clone()
	flipped.LastCommit[1].LeafHash[0] ^= 1
	reordered := clone()
	reordered.LastCommit[0], reordered.LastCommit[1] = reordered.LastCommit[1], reordered.LastCommit[0]
	shortened := clone()
	shortened.LastCommit = shortened.LastCommit[:3]
	emptied := clone()
	emptied.LastCommit = []PrunedCommitSig{}
	for name, p := range map[string]*PrunedBlock{"flipped": flipped, "reordered": reordered, "shortened": shortened, "emptied": emptied} {
		if err := p.VerifyAgainstHeader(); err == nil {
			t.Fatalf("%s commit verified", name)
		}
	}
}

func TestVerifyDetectsHeightMismatchAndGarbage(t *testing.T) {
	p := mustBuild(t, blockAt(t, 5, 2), ModeLeafHashes)
	p.Height = 6
	if err := p.VerifyAgainstHeader(); err == nil {
		t.Fatal("height not checked")
	}
	for name, mutate := range map[string]func(*PrunedBlock){
		"header":   func(p *PrunedBlock) { p.HeaderProto = []byte{0xff, 0xff} },
		"data":     func(p *PrunedBlock) { p.DataProto = []byte{0xff, 0xff} },
		"evidence": func(p *PrunedBlock) { p.EvidenceProto = []byte{0xff, 0xff} },
	} {
		q := mustBuild(t, blockAt(t, 5, 2), ModeLeafHashes)
		mutate(q)
		if err := q.VerifyAgainstHeader(); err == nil {
			t.Fatalf("garbage %s verified", name)
		}
	}
}

// Review Focus 4: height one has no previous commit.
func TestHeightOneEmptyLastCommit(t *testing.T) {
	// A nil commit leaves LastCommitHash empty; the node's own first block
	// carries an empty commit, whose hash is the empty merkle root.
	for name, b := range map[string]*types.Block{
		"nil commit":   types.MakeBlock(1, txs(2), nil, nil),
		"empty commit": types.MakeBlock(1, txs(2), &types.Commit{}, nil),
	} {
		for _, mode := range []Mode{ModeLeafHashes, ModeDropCommits} {
			p, err := BuildPrunedBlock(b, mode)
			if err != nil {
				t.Fatalf("%s %s: %v", name, mode, err)
			}
			if err = p.VerifyAgainstHeader(); err != nil {
				t.Fatalf("%s %s: %v", name, mode, err)
			}
			if mode == ModeLeafHashes && (p.LastCommit == nil || len(p.LastCommit) != 0) {
				t.Fatalf("%s: leaf_hashes keeps an empty, non-nil list: %#v", name, p.LastCommit)
			}
		}
	}
	// An empty list cannot stand in for a real commit hash.
	p := mustBuild(t, blockAt(t, 5, 2), ModeLeafHashes)
	p.LastCommit = []PrunedCommitSig{}
	if err := p.VerifyAgainstHeader(); err == nil {
		t.Fatal("empty commit list verified against a real commit hash")
	}
}

func TestPrunedSizeLeafHashes(t *testing.T) {
	b := blockAt(t, 5, 16)
	p := mustBuild(t, b, ModeLeafHashes)
	raw, err := json.Marshal(p.LastCommit)
	if err != nil {
		t.Fatal(err)
	}
	if len(raw) >= 16*140 {
		t.Fatalf("pruned commit is %d B", len(raw))
	}
	var full int
	for _, s := range b.LastCommit.Signatures {
		full += len(s.Signature)
	}
	if full < 16*3309 {
		t.Fatalf("test commit carries %d signature bytes", full)
	}
	t.Logf("16 signatures: %d B pruned vs %d B signatures", len(raw), full)
}

func TestJSONRoundTripKeepsNilAndEmptyApart(t *testing.T) {
	for _, mode := range []Mode{ModeLeafHashes, ModeDropCommits} {
		for _, b := range []*types.Block{blockAt(t, 5, 3), types.MakeBlock(1, txs(1), nil, nil)} {
			p := mustBuild(t, b, mode)
			raw, err := json.Marshal(p)
			if err != nil {
				t.Fatal(err)
			}
			var q PrunedBlock
			if err = json.Unmarshal(raw, &q); err != nil {
				t.Fatal(err)
			}
			if (q.LastCommit == nil) != (p.LastCommit == nil) || len(q.LastCommit) != len(p.LastCommit) {
				t.Fatalf("%s: %#v became %#v", mode, p.LastCommit, q.LastCommit)
			}
			for i := range p.LastCommit {
				if p.LastCommit[i].LeafHash != q.LastCommit[i].LeafHash || p.LastCommit[i].TimestampUnixNano != q.LastCommit[i].TimestampUnixNano ||
					!bytes.Equal(p.LastCommit[i].Address, q.LastCommit[i].Address) || p.LastCommit[i].Flag != q.LastCommit[i].Flag {
					t.Fatalf("%s sig %d: %+v became %+v", mode, i, p.LastCommit[i], q.LastCommit[i])
				}
			}
			if err = q.VerifyAgainstHeader(); err != nil {
				t.Fatal(err)
			}
		}
	}
	var bad PrunedCommitSig
	if err := json.Unmarshal([]byte(`{"f":2,"a":"","t":0,"h":"AAAA"}`), &bad); err == nil {
		t.Fatal("short leaf hash decoded")
	}
}

// First blocks have a zero LastBlockID, at the chain's initial height whatever it is.
func TestEmptyCommitAcceptedForFirstBlockAtInitialHeight(t *testing.T) {
	for _, height := range []int64{1, 7} {
		for name, commit := range map[string]*types.Commit{"nil": nil, "empty": {}} {
			b := types.MakeBlock(height, txs(2), commit, nil)
			b.ChainID = testChain
			b.ValidatorsHash = testValidatorsHash
			if !b.LastBlockID.IsZero() {
				t.Fatal("fixture first block has a last block id")
			}
			p := mustBuild(t, b, ModeLeafHashes)
			if err := p.VerifyAgainstHeader(); err != nil {
				t.Fatalf("height %d, %s commit: %v", height, name, err)
			}
			a := openArchive(t, dbm.NewMemDB(), ModeLeafHashes)
			if err := a.Put(p); err != nil {
				t.Fatalf("height %d, %s commit: %v", height, name, err)
			}
		}
	}
}

// Above the first block an empty commit is not a commit.
func TestEmptyCommitRejectedAboveFirstBlock(t *testing.T) {
	for name, commit := range map[string]*types.Commit{"nil": nil, "empty": {}} {
		b := withPrior(types.MakeBlock(5, txs(2), commit, nil))
		b.LastCommitHash = nil
		p := mustBuild(t, b, ModeLeafHashes)
		if len(p.LastCommit) != 0 || p.LastCommit == nil || len(decodeHeader(t, p.HeaderProto).LastCommitHash) != 0 {
			t.Fatalf("%s: fixture is not an empty list with an empty hash", name)
		}
		if err := p.VerifyAgainstHeader(); err == nil {
			t.Fatalf("%s: empty commit and empty hash verified at height 5", name)
		}
		a := openArchive(t, dbm.NewMemDB(), ModeLeafHashes)
		if err := a.Put(p); err == nil || a.ArchivedHeight() != 0 {
			t.Fatalf("%s: Put took it: %v", name, err)
		}
		// The empty root does not rescue an empty list either.
		b = withPrior(types.MakeBlock(5, txs(2), &types.Commit{}, nil))
		if len(b.LastCommitHash) == 0 {
			t.Fatal("empty commit has no hash")
		}
		if err := mustBuild(t, b, ModeLeafHashes).VerifyAgainstHeader(); err == nil {
			t.Fatal("empty commit with the empty root verified at height 5")
		}
	}
	// A real commit with an emptied hash does not verify either.
	p := mustBuild(t, blockAt(t, 5, 2), ModeLeafHashes)
	h := decodeHeader(t, p.HeaderProto)
	h.LastCommitHash = nil
	p.HeaderProto, _ = h.Marshal()
	if err := p.VerifyAgainstHeader(); err == nil {
		t.Fatal("empty hash verified over a non-empty commit")
	}
}
