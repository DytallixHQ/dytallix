package towerlight

import (
	"bytes"
	"encoding/hex"
	"errors"
	"testing"
	"time"

	"github.com/cometbft/cometbft/crypto/tmhash"
	"github.com/cometbft/cometbft/types"
)

// testEpochLength is the fixtures' epoch length: epoch e is block 4e.
const testEpochLength = 4

func testOptions() Options {
	opts := DefaultOptions()
	opts.EpochLength = testEpochLength
	opts.ChainID = testChain
	opts.TrustEffectiveEpoch = new(uint64)
	return opts
}

func mustVerify(t *testing.T, b *Bundle, trusted *TrustedHeader, height int64, want *types.LightBlock) {
	t.Helper()
	got, err := VerifyHeaderWith(b, trusted, height, testOptions())
	if err != nil {
		t.Fatalf("height %d: %v", height, err)
	}
	if !bytes.Equal(got.Hash(), want.Hash()) || got.Height != height {
		t.Fatalf("height %d: verified header %X, want %X", height, got.Hash(), want.Hash())
	}
}

func mustReject(t *testing.T, b *Bundle, trusted *TrustedHeader, height int64, want error) {
	t.Helper()
	got, err := VerifyHeaderWith(b, trusted, height, testOptions())
	if !errors.Is(err, want) {
		t.Fatalf("height %d: got header %v, error %v; want %v", height, got != nil, err, want)
	}
}

func TestVerifyOldHeaderViaCertificate(t *testing.T) {
	f := newRotationFixture(t)
	// Block 2 through the genesis key's certificate of block 4; block 5
	// through the rotated key's certificate of block 8; block 12 is itself
	// certified.
	for _, h := range []int64{2, 4, 5, 8, 12} {
		mustVerify(t, f.bundle, nil, h, f.chain[h])
	}
	mustReject(t, f.bundle, nil, 13, ErrNoCertificate)
}

func TestRejectsWrongTrustKey(t *testing.T) {
	f := newRotationFixture(t)
	f.bundle.TrustKeyHex = newCommittee(t).hex()
	mustReject(t, f.bundle, nil, 2, ErrKeySchedule)
}

func TestRejectsMissingRotation(t *testing.T) {
	f := newRotationFixture(t)
	f.bundle.Rotations = nil
	mustReject(t, f.bundle, nil, 5, ErrKeySchedule)
	// Without B's certificates the rest still verifies, so the rejection is
	// the missing rotation's.
	f.bundle.Certificates = f.bundle.Certificates[:1]
	mustVerify(t, f.bundle, nil, 2, f.chain[2])
}

func TestRejectsRotationSignedByWrongKey(t *testing.T) {
	f := newRotationFixture(t)
	other := newCommittee(t)
	// Signed and named by a key that is not the one before it.
	f.bundle.Rotations = []string{other.rotate(t, f.b, 2)}
	mustReject(t, f.bundle, nil, 5, ErrKeySchedule)
	// Named as the genesis key's but signed by another.
	raw, _ := hex.DecodeString(other.rotate(t, f.b, 2))
	copy(raw[9+1952:9+1952+32], f.a.id[:])
	f.bundle.Rotations = []string{hex.EncodeToString(raw)}
	mustReject(t, f.bundle, nil, 5, ErrSignature)
}

func TestRejectsBrokenHashChain(t *testing.T) {
	f := newRotationFixture(t)
	mustVerify(t, f.bundle, nil, 1, f.chain[1])
	// Header 2 changed: header 3 no longer links to it.
	changed := *f.chain[2].Header
	changed.AppHash = tmhash.Sum([]byte("changed"))
	encoded, err := EncodeHeader(&changed)
	if err != nil {
		t.Fatal(err)
	}
	f.bundle.Headers[1] = HeaderEntry{Height: 2, HeaderProtoHex: encoded}
	mustReject(t, f.bundle, nil, 1, ErrHashChain)
	mustReject(t, f.bundle, nil, 2, ErrHashChain)
	mustVerify(t, f.bundle, nil, 3, f.chain[3])
	// The certified header itself changed, still linking back to header 3.
	f = newRotationFixture(t)
	changed = *f.chain[4].Header
	changed.AppHash = tmhash.Sum([]byte("changed"))
	if encoded, err = EncodeHeader(&changed); err != nil {
		t.Fatal(err)
	}
	f.bundle.Headers[3] = HeaderEntry{Height: 4, HeaderProtoHex: encoded}
	mustReject(t, f.bundle, nil, 3, ErrHashChain)
	// A header filed under another height.
	f = newRotationFixture(t)
	f.bundle.Headers[3] = f.bundle.Headers[1]
	f.bundle.Headers[3].Height = 4
	mustReject(t, f.bundle, nil, 3, ErrHashChain)
	// A header missing from the chain.
	f = newRotationFixture(t)
	f.bundle.Headers = append(f.bundle.Headers[:2:2], f.bundle.Headers[3:]...)
	mustReject(t, f.bundle, nil, 2, ErrHashChain)
}

func TestRejectsCertificateOutsideItsKeyWindow(t *testing.T) {
	// Ruling R22: B's window starts at epoch 2, so B cannot certify epoch 1.
	f := newRotationFixture(t)
	f.bundle.Certificates = []string{f.b.certify(t, 1, f.chain[4])}
	mustReject(t, f.bundle, nil, 2, ErrKeySchedule)
	// And A's ends there, so A cannot certify epoch 3.
	f = newRotationFixture(t)
	f.bundle.Certificates = []string{f.a.certify(t, 1, f.chain[4]), f.a.certify(t, 3, f.chain[12])}
	mustReject(t, f.bundle, nil, 9, ErrKeySchedule)
	// A rotation that does not move the epoch forward is refused.
	f = newRotationFixture(t)
	f.bundle.Rotations = []string{f.a.rotate(t, f.b, 0)}
	f.bundle.Certificates = []string{f.b.certify(t, 1, f.chain[4])}
	mustReject(t, f.bundle, nil, 2, ErrKeySchedule)
}

func TestRejectsTamperedCertificate(t *testing.T) {
	f := newRotationFixture(t)
	raw, _ := hex.DecodeString(f.bundle.Certificates[1])
	raw[len(raw)-1] ^= 1
	f.bundle.Certificates[1] = hex.EncodeToString(raw)
	mustReject(t, f.bundle, nil, 5, ErrSignature)
	// Certificates out of epoch order.
	f = newRotationFixture(t)
	c := f.bundle.Certificates
	f.bundle.Certificates = []string{c[0], c[2], c[1]}
	mustReject(t, f.bundle, nil, 5, ErrMalformed)
}

func TestAcceptsValidReanchor(t *testing.T) {
	f := newReanchorFixture(t, nil)
	for _, h := range []int64{2, 5, 6, 8} {
		mustVerify(t, f.bundle, f.trusted, h, f.chain[h])
	}
	// The same walk with every block, all adjacent.
	f.bundle.Reanchors[0].LightBlocksProtoHex = lightBlocks(t, f.chain, 4, 5, 6, 7)
	mustVerify(t, f.bundle, f.trusted, 6, f.chain[6])
	// And with one non-adjacent step straight to H+1.
	f.bundle.Reanchors[0].LightBlocksProtoHex = lightBlocks(t, f.chain, 7)
	mustVerify(t, f.bundle, f.trusted, 6, f.chain[6])
}

func TestRejectsReanchorWithoutTrustedHeader(t *testing.T) {
	f := newReanchorFixture(t, nil)
	mustReject(t, f.bundle, nil, 6, ErrNoTrustedHeader)
	// Even a target the genesis key certifies: the bundle carries a re-anchor.
	mustReject(t, f.bundle, nil, 2, ErrNoTrustedHeader)
}

func TestRejectsForgedReanchor(t *testing.T) {
	// Valid light blocks, but a self-consistent proof of a record naming an
	// attacker's key: its application hash is not header 7's.
	f := newReanchorFixture(t, nil)
	attacker := newCommittee(t)
	forged, _ := keyProof(t, 6, KeyRecordKey, recordValue(t, &CommitteeKeyRecord{Schema: 1, Current: attacker.pub, CurrentEffectiveEpoch: 2, FloorEpoch: 2}))
	f.bundle.Reanchors[0].KeyProofHex = forged
	f.bundle.Certificates[1] = attacker.certify(t, 2, f.chain[8])
	mustReject(t, f.bundle, f.trusted, 6, ErrKeyProof)

	// The real proof with the attacker's record swapped in as its value.
	f = newReanchorFixture(t, nil)
	raw, _ := hex.DecodeString(f.bundle.Reanchors[0].KeyProofHex)
	view, err := ParseStateProofView(raw)
	if err != nil {
		t.Fatal(err)
	}
	swapped, _ := keyProof(t, 6, KeyRecordKey, recordValue(t, &CommitteeKeyRecord{Schema: 1, Current: attacker.pub, CurrentEffectiveEpoch: 2, FloorEpoch: 2}))
	raw, _ = hex.DecodeString(swapped)
	other, err := ParseStateProofView(raw)
	if err != nil {
		t.Fatal(err)
	}
	view.Value, view.Leaf = other.Value, other.Leaf
	if raw, err = view.Marshal(); err != nil {
		t.Fatal(err)
	}
	f.bundle.Reanchors[0].KeyProofHex = hex.EncodeToString(raw)
	f.bundle.Certificates[1] = attacker.certify(t, 2, f.chain[8])
	mustReject(t, f.bundle, f.trusted, 6, ErrKeyProof)

	// A proof of the record at another state height than the re-anchor names.
	f = newReanchorFixture(t, nil)
	f.bundle.Reanchors[0].Height = 5
	f.bundle.Reanchors[0].LightBlocksProtoHex = lightBlocks(t, f.chain, 4, 6)
	mustReject(t, f.bundle, f.trusted, 6, ErrKeyProof)
}

func TestRejectsProofOfAnotherStateKey(t *testing.T) {
	// A record-shaped value under another key, committed by the real chain.
	f := newReanchorFixture(t, nil)
	value := recordValue(t, &CommitteeKeyRecord{Schema: 1, Current: f.c.pub, CurrentEffectiveEpoch: 2, FloorEpoch: 2})
	proof, app := keyProof(t, 6, "consensus:tower:v1:status", value)
	f.chain = buildChain(t, f.vals, 1, 9, types.BlockID{}, map[int64][]byte{7: app[:]})
	f.bundle.Certificates = []string{f.a.certify(t, 1, f.chain[4]), f.c.certify(t, 2, f.chain[8])}
	f.bundle.Headers = headerEntries(t, f.chain, 2, 8)
	f.bundle.Reanchors[0].LightBlocksProtoHex = lightBlocks(t, f.chain, 4, 6, 7)
	f.bundle.Reanchors[0].KeyProofHex = proof
	f.trusted = trustedAt(t, f.chain[3])
	mustReject(t, f.bundle, f.trusted, 6, ErrKeyProof)
}

func TestRejectsReanchorWithUnanchoredValidatorSet(t *testing.T) {
	f := newReanchorFixture(t, nil)
	// A self-consistent fake: its own validator set signs blocks 4..7 that
	// follow the trusted header 3, and block 7 commits a proof of C.
	fake := newValidators(t, 2)
	proof, app := keyProof(t, 6, KeyRecordKey, recordValue(t, &CommitteeKeyRecord{Schema: 1, Current: f.c.pub, CurrentEffectiveEpoch: 2, FloorEpoch: 2}))
	forged := buildChain(t, fake, 4, 7, f.chain[3].Commit.BlockID, map[int64][]byte{7: app[:]})
	f.bundle.Reanchors[0].KeyProofHex = proof
	// Adjacent from the trusted header: the set is not header 3's next set.
	f.bundle.Reanchors[0].LightBlocksProtoHex = lightBlocks(t, forged, 4, 5, 6, 7)
	mustReject(t, f.bundle, f.trusted, 6, ErrReanchor)
	// Skipping: no trusted validator signed block 7.
	f.bundle.Reanchors[0].LightBlocksProtoHex = lightBlocks(t, forged, 7)
	mustReject(t, f.bundle, f.trusted, 6, ErrReanchor)
	// The fake's own last block as the trusted header would verify: the
	// rejection is the anchoring's.
	mustVerify(t, f.bundle, trustedAt(t, forged[6]), 6, f.chain[6])
}

func TestRejectsReanchorWalkNotEndingAtHPlusOne(t *testing.T) {
	f := newReanchorFixture(t, nil)
	f.bundle.Reanchors[0].LightBlocksProtoHex = lightBlocks(t, f.chain, 4, 6)
	mustReject(t, f.bundle, f.trusted, 6, ErrReanchor)
	f.bundle.Reanchors[0].LightBlocksProtoHex = lightBlocks(t, f.chain, 4, 6, 7, 8)
	mustReject(t, f.bundle, f.trusted, 6, ErrReanchor)
	f.bundle.Reanchors[0].LightBlocksProtoHex = lightBlocks(t, f.chain, 6, 4, 7)
	mustReject(t, f.bundle, f.trusted, 6, ErrReanchor)
	// A trusted header at or past H+1.
	f.bundle.Reanchors[0].LightBlocksProtoHex = lightBlocks(t, f.chain, 8)
	mustReject(t, f.bundle, trustedAt(t, f.chain[7]), 6, ErrReanchor)
}

func TestRejectsUnusableTrustedHeader(t *testing.T) {
	f := newReanchorFixture(t, nil)
	// Expired: the chain is an hour old.
	opts := testOptions()
	opts.TrustingPeriod = time.Minute
	if _, err := VerifyHeaderWith(f.bundle, f.trusted, 6, opts); !errors.Is(err, ErrReanchor) {
		t.Fatalf("expired trusted header: %v", err)
	}
	// A validator set that is not the trusted header's.
	other, err := EncodeValidatorSet(newValidators(t, 2).set)
	if err != nil {
		t.Fatal(err)
	}
	bad := *f.trusted
	bad.ValidatorSetProtoHex = other
	mustReject(t, f.bundle, &bad, 6, ErrReanchor)
	// A height that is not the header's.
	bad = *f.trusted
	bad.Height = 2
	mustReject(t, f.bundle, &bad, 6, ErrReanchor)
	// No trust time.
	bad = *f.trusted
	bad.TrustedAt = time.Time{}
	mustReject(t, f.bundle, &bad, 6, ErrReanchor)
}

func TestReanchorWindowMirrorsTheRecord(t *testing.T) {
	// R22/R16: C is effective from epoch 3, so it cannot certify epoch 2.
	f := newReanchorFixture(t, func(c committee) *CommitteeKeyRecord {
		return &CommitteeKeyRecord{Schema: 1, Current: c.pub, CurrentEffectiveEpoch: 3, FloorEpoch: 2}
	})
	mustReject(t, f.bundle, f.trusted, 6, ErrKeySchedule)
	// A pending key from epoch 2 ends C's window there: C certifies epoch 1
	// but not epoch 2.
	pending := newCommittee(t)
	f = newReanchorFixture(t, func(c committee) *CommitteeKeyRecord {
		return &CommitteeKeyRecord{Schema: 1, Current: c.pub, CurrentEffectiveEpoch: 1, FloorEpoch: 1, Pending: &PendingKey{Key: pending.pub, EffectiveEpoch: 2}}
	})
	f.bundle.Certificates = []string{f.c.certify(t, 1, f.chain[4])}
	mustVerify(t, f.bundle, f.trusted, 3, f.chain[3])
	f.bundle.Certificates = append(f.bundle.Certificates, f.c.certify(t, 2, f.chain[8]))
	mustReject(t, f.bundle, f.trusted, 6, ErrKeySchedule)
	// The pending key's rotation, by C, carries the schedule on.
	f.bundle.Rotations = []string{f.c.rotate(t, pending, 2)}
	f.bundle.Certificates[1] = pending.certify(t, 2, f.chain[8])
	mustVerify(t, f.bundle, f.trusted, 6, f.chain[6])
	// A rotation by C to a key other than the proven pending one is refused.
	other := newCommittee(t)
	f.bundle.Rotations = []string{f.c.rotate(t, other, 2)}
	f.bundle.Certificates[1] = other.certify(t, 2, f.chain[8])
	mustReject(t, f.bundle, f.trusted, 6, ErrKeySchedule)
	// A re-anchor from the genesis key's own first epoch replaces it.
	f = newReanchorFixture(t, func(c committee) *CommitteeKeyRecord {
		return &CommitteeKeyRecord{Schema: 1, Current: c.pub, CurrentEffectiveEpoch: 0}
	})
	f.bundle.Certificates = []string{f.c.certify(t, 1, f.chain[4]), f.c.certify(t, 2, f.chain[8])}
	mustVerify(t, f.bundle, f.trusted, 2, f.chain[2])
}

func TestRejectsMalformedBundles(t *testing.T) {
	f := newRotationFixture(t)
	for name, mutate := range map[string]func(b *Bundle){
		"no chain":         func(b *Bundle) { b.ChainID = "" },
		"other chain":      func(b *Bundle) { b.ChainID = "other" },
		"short trust key":  func(b *Bundle) { b.TrustKeyHex = b.TrustKeyHex[:100] },
		"bad certificate":  func(b *Bundle) { b.Certificates[0] = "zz" },
		"short rotation":   func(b *Bundle) { b.Rotations[0] = b.Rotations[0][:200] },
		"duplicate header": func(b *Bundle) { b.Headers[2] = b.Headers[1] },
		"header height":    func(b *Bundle) { b.Headers[1].Height = 3 },
	} {
		t.Run(name, func(t *testing.T) {
			b := *f.bundle
			b.Certificates = append([]string(nil), f.bundle.Certificates...)
			b.Rotations = append([]string(nil), f.bundle.Rotations...)
			b.Headers = append([]HeaderEntry(nil), f.bundle.Headers...)
			mutate(&b)
			if _, err := VerifyHeaderWith(&b, nil, 2, testOptions()); err == nil {
				t.Fatal("accepted")
			}
		})
	}
	if _, err := VerifyHeaderWith(nil, nil, 2, testOptions()); !errors.Is(err, ErrMalformed) {
		t.Fatalf("nil bundle: %v", err)
	}
	if _, err := VerifyHeaderWith(f.bundle, nil, 0, testOptions()); !errors.Is(err, ErrMalformed) {
		t.Fatalf("height 0: %v", err)
	}
}

func TestRejectsReanchorBlockNotFollowingTrusted(t *testing.T) {
	// The real validators sign blocks 4..7 of a fork that does not follow
	// header 3. Their set links, so only the block linkage refuses it.
	f := newReanchorFixture(t, nil)
	raw, _ := hex.DecodeString(f.bundle.Reanchors[0].KeyProofHex)
	view, err := ParseStateProofView(raw)
	if err != nil {
		t.Fatal(err)
	}
	app, _ := hex.DecodeString(view.AppHash)
	elsewhere := types.BlockID{Hash: tmhash.Sum([]byte("elsewhere")), PartSetHeader: types.PartSetHeader{Total: 1, Hash: tmhash.Sum([]byte("parts"))}}
	fork := buildChain(t, f.vals, 4, 7, elsewhere, map[int64][]byte{7: app})
	f.bundle.Reanchors[0].LightBlocksProtoHex = lightBlocks(t, fork, 4, 5, 6, 7)
	mustReject(t, f.bundle, f.trusted, 6, ErrReanchor)
	f.bundle.Reanchors[0].LightBlocksProtoHex = lightBlocks(t, f.chain, 4, 5, 6, 7)
	mustVerify(t, f.bundle, f.trusted, 6, f.chain[6])
}

func TestRejectsHeaderBeforeTheFirstBlock(t *testing.T) {
	// A chain whose first block is 5 (zero LastBlockID): no header 4 links
	// to it, even one without a hash.
	a := newCommittee(t)
	chain := buildChain(t, newValidators(t, 1), 5, 8, types.BlockID{}, nil)
	b := &Bundle{ChainID: testChain, TrustKeyHex: a.hex(), Certificates: []string{a.certify(t, 2, chain[8])}, Headers: headerEntries(t, chain, 5, 8)}
	mustVerify(t, b, nil, 5, chain[5])
	fake := *chain[5].Header
	fake.Height, fake.ValidatorsHash, fake.LastBlockID = 4, nil, types.BlockID{}
	encoded, err := EncodeHeader(&fake)
	if err != nil {
		t.Fatal(err)
	}
	b.Headers = append(b.Headers, HeaderEntry{Height: 4, HeaderProtoHex: encoded})
	mustReject(t, b, nil, 4, ErrHashChain)
}

func TestRejectsReusedKey(t *testing.T) {
	// Ruling R11: B rotating back to the genesis key is refused, though
	// every signature verifies.
	f := newRotationFixture(t)
	f.bundle.Rotations = append(f.bundle.Rotations, f.b.rotate(t, f.a, 3))
	f.bundle.Certificates[2] = f.a.certify(t, 3, f.chain[12])
	mustReject(t, f.bundle, nil, 9, ErrKeySchedule)
}

func TestRejectsProofOfAnotherStateHeight(t *testing.T) {
	// A proof of state 6 committed, against the chain's rule, in header 6:
	// the re-anchor names state 5, whose application hash header 6 holds.
	f := newReanchorFixture(t, nil)
	proof, app := keyProof(t, 6, KeyRecordKey, recordValue(t, &CommitteeKeyRecord{Schema: 1, Current: f.c.pub, CurrentEffectiveEpoch: 2, FloorEpoch: 2}))
	f.chain = buildChain(t, f.vals, 1, 9, types.BlockID{}, map[int64][]byte{6: app[:]})
	f.bundle.Certificates = []string{f.a.certify(t, 1, f.chain[4]), f.c.certify(t, 2, f.chain[8])}
	f.bundle.Headers = headerEntries(t, f.chain, 2, 8)
	f.bundle.Reanchors[0] = Reanchor{Height: 5, LightBlocksProtoHex: lightBlocks(t, f.chain, 4, 5, 6), KeyProofHex: proof}
	f.trusted = trustedAt(t, f.chain[3])
	mustReject(t, f.bundle, f.trusted, 6, ErrKeyProof)
}

func TestRejectsCertificateHeightNotEpochTimesLength(t *testing.T) {
	// Ruling R25: A's window is [0, 2), but a certificate labelled epoch 1
	// for block 12 (epoch 3, B's) must not verify through A.
	f := newRotationFixture(t)
	f.bundle.Certificates = []string{f.a.certify(t, 1, f.chain[12])}
	mustReject(t, f.bundle, nil, 9, ErrCertificateHeight)
	// Checked for every certificate, not only the chosen one.
	f = newRotationFixture(t)
	f.bundle.Certificates = append(f.bundle.Certificates, f.b.certify(t, 4, f.chain[12]))
	mustReject(t, f.bundle, nil, 2, ErrCertificateHeight)
	// An epoch whose block height overflows.
	f = newRotationFixture(t)
	f.bundle.Certificates = []string{f.a.certify(t, 1<<62, f.chain[4])}
	mustReject(t, f.bundle, nil, 2, ErrCertificateHeight)
	// The epoch length is the caller's: a different pinned length refuses
	// the same bundle.
	f = newRotationFixture(t)
	opts := testOptions()
	opts.EpochLength = 2
	if _, err := VerifyHeaderWith(f.bundle, nil, 2, opts); !errors.Is(err, ErrCertificateHeight) {
		t.Fatalf("epoch length 2: %v", err)
	}
}

func TestEpochLengthMustBePinned(t *testing.T) {
	f := newRotationFixture(t)
	opts := testOptions()
	opts.EpochLength = 0
	if _, err := VerifyHeaderWith(f.bundle, nil, 2, opts); !errors.Is(err, ErrMalformed) {
		t.Fatalf("epoch length 0: %v", err)
	}
	// The brief's signature has no options, so no pinned length: it refuses.
	if _, err := VerifyHeader(f.bundle, nil, 2); !errors.Is(err, ErrMalformed) {
		t.Fatalf("VerifyHeader without a pinned epoch length: %v", err)
	}
	// A bundle's own epoch length is ignored.
	f.bundle.EpochLength = 2
	mustVerify(t, f.bundle, nil, 2, f.chain[2])
	f.bundle.EpochLength = 4
	opts = testOptions()
	opts.TrustingPeriod, opts.EpochLength = time.Hour, 2
	if _, err := VerifyHeaderWith(f.bundle, nil, 2, opts); !errors.Is(err, ErrCertificateHeight) {
		t.Fatalf("bundle epoch length used: %v", err)
	}
}

// Ruling R33: the chain ID is pinned by the caller, like the genesis key; a
// bundle of another chain is refused.
func TestChainIDMustBePinned(t *testing.T) {
	f := newRotationFixture(t)
	opts := testOptions()
	opts.ChainID = ""
	if _, err := VerifyHeaderWith(f.bundle, nil, 2, opts); !errors.Is(err, ErrMalformed) {
		t.Fatalf("no chain id pinned: %v", err)
	}
	opts.ChainID = "another-chain"
	if _, err := VerifyHeaderWith(f.bundle, nil, 2, opts); !errors.Is(err, ErrChainID) {
		t.Fatalf("bundle of another chain: %v", err)
	}
}

// Ruling R30: the genesis key certifies from its pinned first epoch, as the
// chain's configured initial_effective_epoch; nothing earlier verifies.
func TestTrustEffectiveEpochMustBePinned(t *testing.T) {
	f := newRotationFixture(t)
	opts := testOptions()
	opts.TrustEffectiveEpoch = nil
	if _, err := VerifyHeaderWith(f.bundle, nil, 2, opts); !errors.Is(err, ErrMalformed) {
		t.Fatalf("no effective epoch pinned: %v", err)
	}
	// A certifies epoch 1: pinned at 1 it verifies, pinned at 2 it does not.
	for epoch, want := range map[uint64]error{1: nil, 2: ErrKeySchedule} {
		opts = testOptions()
		opts.TrustEffectiveEpoch = &epoch
		_, err := VerifyHeaderWith(f.bundle, nil, 2, opts)
		if !errors.Is(err, want) {
			t.Fatalf("pinned at %d: %v", epoch, err)
		}
	}
}

// Ruling R28: a re-anchor ends every earlier key at the floor epoch the
// proven record holds, where the chain stopped accepting them, not at the
// new key's first epoch.
func TestReanchorEndsOutgoingKeysAtTheFloor(t *testing.T) {
	record := func(c committee) *CommitteeKeyRecord {
		return &CommitteeKeyRecord{Schema: 1, Current: c.pub, CurrentEffectiveEpoch: 3, FloorEpoch: 2}
	}
	// The outgoing genesis key's certificate for epoch 1 still verifies; its
	// certificate for epoch 2, which the chain never admitted, does not.
	f := newReanchorFixture(t, record)
	f.bundle.Certificates = []string{f.a.certify(t, 1, f.chain[4])}
	mustVerify(t, f.bundle, f.trusted, 3, f.chain[3])
	f.bundle.Certificates = append(f.bundle.Certificates, f.a.certify(t, 2, f.chain[8]))
	mustReject(t, f.bundle, f.trusted, 6, ErrKeySchedule)
	// A key the genesis key rotated to, never promoted before the
	// re-anchor, certifies nothing at or after the floor either.
	pending := newCommittee(t)
	f = newReanchorFixture(t, record)
	f.bundle.Rotations = []string{f.a.rotate(t, pending, 2)}
	f.bundle.Certificates = []string{f.a.certify(t, 1, f.chain[4]), pending.certify(t, 2, f.chain[8])}
	mustReject(t, f.bundle, f.trusted, 6, ErrKeySchedule)
	// A proven record whose floor is after its key's first epoch is refused
	// (the chain never writes one).
	f = newReanchorFixture(t, nil)
	value := []byte(`{"schema":1,"current":"` + f.c.hex() + `","current_effective_epoch":2,"floor_epoch":3,"pending":null}`)
	proof, app := keyProof(t, 6, KeyRecordKey, value)
	f.chain = buildChain(t, f.vals, 1, 9, types.BlockID{}, map[int64][]byte{7: app[:]})
	f.bundle.Certificates = []string{f.a.certify(t, 1, f.chain[4]), f.c.certify(t, 2, f.chain[8])}
	f.bundle.Headers = headerEntries(t, f.chain, 2, 8)
	f.bundle.Reanchors = []Reanchor{{Height: 6, LightBlocksProtoHex: lightBlocks(t, f.chain, 4, 6, 7), KeyProofHex: proof}}
	f.trusted = trustedAt(t, f.chain[3])
	mustReject(t, f.bundle, f.trusted, 6, ErrKeyProof)
}
