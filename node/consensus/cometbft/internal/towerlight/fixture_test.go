package towerlight

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"testing"
	"time"

	"dytallix.local/consensus/cometbft/internal/tower"
	circl "github.com/cloudflare/circl/sign/mldsa/mldsa65"
	"github.com/cometbft/cometbft/crypto/mldsa65"
	"github.com/cometbft/cometbft/crypto/tmhash"
	cmtproto "github.com/cometbft/cometbft/proto/tendermint/types"
	cmtversion "github.com/cometbft/cometbft/proto/tendermint/version"
	"github.com/cometbft/cometbft/types"
	"github.com/cometbft/cometbft/version"
)

const testChain = "towerlight-test"

// committee is a Tower committee key.
type committee struct {
	pub  []byte
	priv *circl.PrivateKey
	id   [32]byte
}

func newCommittee(t *testing.T) committee {
	t.Helper()
	pk, sk, err := circl.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	pub, err := pk.MarshalBinary()
	if err != nil {
		t.Fatal(err)
	}
	return committee{pub: pub, priv: sk, id: tower.KeyID(pub)}
}

func (k committee) hex() string { return hex.EncodeToString(k.pub) }

func (k committee) sign(t *testing.T, msg []byte) []byte {
	t.Helper()
	sig := make([]byte, circl.SignatureSize)
	if err := circl.SignTo(k.priv, msg, nil, false, sig); err != nil {
		t.Fatal(err)
	}
	return sig
}

func encodeCertificate(c tower.Certificate) []byte {
	out := []byte{c.Version}
	out = binary.BigEndian.AppendUint64(out, c.Epoch)
	out = binary.BigEndian.AppendUint64(out, c.Height)
	out = append(out, c.BlockHash[:]...)
	out = append(out, c.Digest[:]...)
	out = append(out, c.KeyID[:]...)
	return append(out, c.Signature...)
}

func encodeRotation(r tower.Rotation) []byte {
	out := []byte{r.Version}
	out = binary.BigEndian.AppendUint64(out, r.EffectiveEpoch)
	out = append(out, r.NewKey...)
	out = append(out, r.SignerKeyID[:]...)
	return append(out, r.Signature...)
}

// certify signs a certificate for the block at height.
func (k committee) certify(t *testing.T, epoch uint64, block *types.LightBlock) string {
	t.Helper()
	c := tower.Certificate{Version: 1, Epoch: epoch, Height: uint64(block.Height), KeyID: k.id}
	copy(c.BlockHash[:], block.Hash())
	copy(c.Digest[:], tmhash.Sum([]byte("opaque digest")))
	msg, err := tower.CertificateMessage(testChain, c)
	if err != nil {
		t.Fatal(err)
	}
	c.Signature = k.sign(t, msg)
	return hex.EncodeToString(encodeCertificate(c))
}

// rotate has k sign the rotation to next.
func (k committee) rotate(t *testing.T, next committee, effective uint64) string {
	t.Helper()
	r := tower.Rotation{Version: 1, EffectiveEpoch: effective, NewKey: next.pub, SignerKeyID: k.id}
	msg, err := tower.RotationMessage(testChain, r)
	if err != nil {
		t.Fatal(err)
	}
	r.Signature = k.sign(t, msg)
	return hex.EncodeToString(encodeRotation(r))
}

// validators is a consensus validator set with its signers in set order.
type validators struct {
	set     *types.ValidatorSet
	signers []types.PrivValidator
}

func newValidators(t *testing.T, n int) validators {
	t.Helper()
	pvs := make([]types.PrivValidator, n)
	list := make([]*types.Validator, n)
	for i := range pvs {
		key, err := mldsa65.GenPrivKey()
		if err != nil {
			t.Fatal(err)
		}
		pvs[i] = types.NewMockPVWithParams(key, false, false)
		list[i] = types.NewValidator(key.PubKey(), 10)
	}
	set := types.NewValidatorSet(list)
	ordered := make([]types.PrivValidator, n)
	for _, pv := range pvs {
		pub, err := pv.GetPubKey()
		if err != nil {
			t.Fatal(err)
		}
		index, _ := set.GetByAddress(pub.Address())
		ordered[index] = pv
	}
	return validators{set: set, signers: ordered}
}

// chainBase is the first header's time: recent, so a week's trusting
// period covers every header and none is in the future.
var chainBase = time.Now().Add(-time.Hour).Truncate(time.Second)

// buildChain signs light blocks from..to, the first following prev, with
// the application hashes in appHash (a default elsewhere).
func buildChain(t *testing.T, vals validators, from, to int64, prev types.BlockID, appHash map[int64][]byte) map[int64]*types.LightBlock {
	t.Helper()
	out := make(map[int64]*types.LightBlock)
	for h := from; h <= to; h++ {
		app := appHash[h]
		if app == nil {
			app = tmhash.Sum([]byte{byte(h)})
		}
		header := &types.Header{
			Version:            cmtversion.Consensus{Block: version.BlockProtocol},
			ChainID:            testChain,
			Height:             h,
			Time:               chainBase.Add(time.Duration(h) * time.Second),
			LastBlockID:        prev,
			ValidatorsHash:     vals.set.Hash(),
			NextValidatorsHash: vals.set.Hash(),
			ConsensusHash:      tmhash.Sum([]byte("params")),
			AppHash:            app,
			ProposerAddress:    vals.set.Validators[0].Address,
		}
		id := types.BlockID{Hash: header.Hash(), PartSetHeader: types.PartSetHeader{Total: 1, Hash: tmhash.Sum([]byte("parts"))}}
		voteSet := types.NewVoteSet(testChain, h, 0, cmtproto.PrecommitType, vals.set)
		extended, err := types.MakeExtCommit(id, h, 0, voteSet, vals.signers, header.Time.Add(time.Second), false)
		if err != nil {
			t.Fatal(err)
		}
		out[h] = &types.LightBlock{
			SignedHeader: &types.SignedHeader{Header: header, Commit: extended.ToCommit()},
			ValidatorSet: vals.set,
		}
		prev = id
	}
	return out
}

func headerEntries(t *testing.T, chain map[int64]*types.LightBlock, from, to int64) []HeaderEntry {
	t.Helper()
	var out []HeaderEntry
	for h := from; h <= to; h++ {
		s, err := EncodeHeader(chain[h].Header)
		if err != nil {
			t.Fatal(err)
		}
		out = append(out, HeaderEntry{Height: h, HeaderProtoHex: s})
	}
	return out
}

func lightBlocks(t *testing.T, chain map[int64]*types.LightBlock, heights ...int64) []string {
	t.Helper()
	var out []string
	for _, h := range heights {
		s, err := EncodeLightBlock(chain[h])
		if err != nil {
			t.Fatal(err)
		}
		out = append(out, s)
	}
	return out
}

func trustedAt(t *testing.T, block *types.LightBlock) *TrustedHeader {
	t.Helper()
	header, err := EncodeHeader(block.Header)
	if err != nil {
		t.Fatal(err)
	}
	vals, err := EncodeValidatorSet(block.ValidatorSet)
	if err != nil {
		t.Fatal(err)
	}
	return &TrustedHeader{Height: block.Height, HeaderProtoHex: header, ValidatorSetProtoHex: vals, TrustedAt: time.Now()}
}

func testAnchor(height uint64) *Anchor {
	return &Anchor{
		Version: 1, Height: height,
		EngineHash: hex.EncodeToString(tmhash.Sum([]byte("engine"))), ParentEngineHash: hex.EncodeToString(tmhash.Sum([]byte("parent"))),
		TimeSeconds: chainBase.Unix(), TimeNanos: 7,
		InputDigest: hex.EncodeToString(tmhash.Sum([]byte("input"))), ResultDigest: hex.EncodeToString(tmhash.Sum([]byte("result"))),
		PriorAppHash: hex.EncodeToString(tmhash.Sum([]byte("prior"))),
	}
}

// keyProof builds a /state/proof view of value under key at height, in a
// two-leaf tree, and returns its hex and the application hash it proves.
func keyProof(t *testing.T, height uint64, key string, value []byte) (string, Hash32) {
	t.Helper()
	leaf := LeafNode{KeyHash: KeyHash([]byte(key)), ValueHash: ValueHash(value)}
	other := []byte("consensus:other")
	sibling := LeafNode{KeyHash: KeyHash(other), ValueHash: ValueHash(other)}
	node := InternalNode{LeftChild: leaf.Hash(), RightChild: sibling.Hash()}
	if leaf.KeyHash[0]&0x80 != 0 {
		node = InternalNode{LeftChild: sibling.Hash(), RightChild: leaf.Hash()}
	}
	root := node.Hash()
	anchor := testAnchor(height)
	app, err := AppHash(height, root, anchor)
	if err != nil {
		t.Fatal(err)
	}
	encoded := base64.StdEncoding.EncodeToString(value)
	leafHex := hex.EncodeToString(sha3Sum(value))
	view := &StateProofView{
		Version: 1, Tree: "jmt-0.12.0/sha3-256", Height: height, Key: hex.EncodeToString([]byte(key)),
		Value: &encoded, Leaf: &leafHex, StateRoot: hex.EncodeToString(root[:]), Anchor: anchor,
		AppHash: hex.EncodeToString(app[:]),
		Proof:   SparseMerkleProof{Leaf: &leaf, Siblings: []ProofNode{{Leaf: &sibling}}},
	}
	raw, err := view.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	return hex.EncodeToString(raw), app
}

func recordValue(t *testing.T, r *CommitteeKeyRecord) []byte {
	t.Helper()
	raw, err := r.Encode()
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

// rotationFixture: genesis key A certifies epoch 1 (block 4), A rotates to B
// from epoch 2, and B certifies epochs 2 and 3 (blocks 8 and 12).
type rotationFixture struct {
	a, b   committee
	chain  map[int64]*types.LightBlock
	bundle *Bundle
}

func newRotationFixture(t *testing.T) *rotationFixture {
	t.Helper()
	f := &rotationFixture{a: newCommittee(t), b: newCommittee(t)}
	f.chain = buildChain(t, newValidators(t, 1), 1, 12, types.BlockID{}, nil)
	f.bundle = &Bundle{
		ChainID:     testChain,
		TrustKeyHex: f.a.hex(),
		Rotations:   []string{f.a.rotate(t, f.b, 2)},
		Certificates: []string{
			f.a.certify(t, 1, f.chain[4]),
			f.b.certify(t, 2, f.chain[8]),
			f.b.certify(t, 3, f.chain[12]),
		},
		Headers: headerEntries(t, f.chain, 1, 12),
	}
	return f
}

// reanchorFixture: genesis key A certifies epoch 1 (block 4); governance
// re-anchors key C from epoch 2, proven at state height 6 (header 7); C
// certifies epoch 2 (block 8). The verifier trusts header 3.
type reanchorFixture struct {
	a, c    committee
	vals    validators
	chain   map[int64]*types.LightBlock
	bundle  *Bundle
	trusted *TrustedHeader
}

func newReanchorFixture(t *testing.T, record func(c committee) *CommitteeKeyRecord) *reanchorFixture {
	t.Helper()
	f := &reanchorFixture{a: newCommittee(t), c: newCommittee(t), vals: newValidators(t, 2)}
	rec := &CommitteeKeyRecord{Schema: 1, Current: f.c.pub, CurrentEffectiveEpoch: 2, FloorEpoch: 2}
	if record != nil {
		rec = record(f.c)
	}
	proof, app := keyProof(t, 6, KeyRecordKey, recordValue(t, rec))
	f.chain = buildChain(t, f.vals, 1, 9, types.BlockID{}, map[int64][]byte{7: app[:]})
	f.bundle = &Bundle{
		ChainID:      testChain,
		TrustKeyHex:  f.a.hex(),
		Certificates: []string{f.a.certify(t, 1, f.chain[4]), f.c.certify(t, 2, f.chain[8])},
		Headers:      headerEntries(t, f.chain, 2, 8),
		Reanchors:    []Reanchor{{Height: 6, LightBlocksProtoHex: lightBlocks(t, f.chain, 4, 6, 7), KeyProofHex: proof}},
	}
	f.trusted = trustedAt(t, f.chain[3])
	return f
}
