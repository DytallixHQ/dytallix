package towerlight

import (
	"bytes"
	"encoding/hex"
	"fmt"
	"math"
	"math/bits"
	"sort"
	"time"

	"dytallix.local/consensus/cometbft/internal/tower"
	"github.com/cometbft/cometbft/crypto/tmhash"
	"github.com/cometbft/cometbft/light"
	"github.com/cometbft/cometbft/types"
)

// Options are the light client parameters of a re-anchor walk.
type Options struct {
	// TrustingPeriod is how long after its time a header stays trusted. It
	// must be below the chain's evidence age.
	TrustingPeriod time.Duration
	// MaxClockDrift is how far into the future a header's time may be.
	MaxClockDrift time.Duration
	// EpochLength is the chain's tower epoch length, pinned by the caller
	// like the genesis key (Ruling R25); a bundle's copy is never used. A
	// certificate for epoch e must be of block e*EpochLength, so its epoch,
	// and so the key window that covers it, cannot be relabelled. Zero is a
	// configuration error.
	EpochLength uint64
	// ChainID is the chain the caller trusts, pinned like the genesis key
	// (Ruling R33): a bundle of any other chain is refused. Empty is a
	// configuration error.
	ChainID string
	// TrustEffectiveEpoch is the genesis key's first epoch, the chain's
	// configured initial_effective_epoch, pinned by the caller (Ruling R30).
	// Nil is a configuration error; zero is a valid pin.
	TrustEffectiveEpoch *uint64
}

// DefaultTrustingPeriod is CometBFT's default state sync trust period.
const DefaultTrustingPeriod = 168 * time.Hour

// DefaultOptions trusts a header for a week from its time, with the upstream
// light client's clock drift. It pins no epoch length, chain ID or genesis
// key epoch: the caller must set EpochLength, ChainID and
// TrustEffectiveEpoch.
func DefaultOptions() Options {
	return Options{TrustingPeriod: DefaultTrustingPeriod, MaxClockDrift: 10 * time.Second}
}

// VerifyHeader is the brief's entry point: VerifyHeaderWith and
// DefaultOptions. DefaultOptions pins no epoch length, chain ID or genesis key
// epoch and a bundle cannot supply them, so VerifyHeader always refuses with
// ErrMalformed; callers use VerifyHeaderWith with them set (Rulings R25, R30,
// R33).
func VerifyHeader(b *Bundle, trusted *TrustedHeader, height int64) (*types.Header, error) {
	return VerifyHeaderWith(b, trusted, height, DefaultOptions())
}

// VerifyHeaderWith returns the header at height, verified from b:
//
//  1. The key schedule mirrors the chain's (Ruling R22). The genesis key
//     (b.TrustKeyHex) certifies from opts.TrustEffectiveEpoch. A rotation's
//     new key takes over
//     from its effective epoch, and the rotation must be signed by the key
//     in force immediately before it. A re-anchored key takes over from the
//     effective epoch of the key record proven at the re-anchor's height, to
//     the application hash of a header the light client verified from
//     trusted. Each key's window ends where the next begins, or where the
//     proven record's pending key takes effect; every key before a re-anchor
//     ends no later than the record's floor epoch, where the chain stopped
//     accepting it (Ruling R28).
//  2. Certificates, in strictly increasing epoch order, must each be signed
//     by the key whose window covers their epoch.
//  3. The first certificate at or above height certifies its block's hash,
//     and the headers chain back from it to height through LastBlockID.
//
// The caller must check b.TrustKeyHex against the genesis key it pins: the
// bundle cannot vouch for its own trust key. The epoch length, chain ID and
// the genesis key's first epoch come from opts, which the caller pins;
// b.EpochLength is ignored and b.ChainID must equal opts.ChainID.
//
// Certificate mode proves that the header was certified by some key in the
// chain of keys from the pinned genesis key, not that the certifying key is
// still current: a bundle may omit later rotations or re-anchors that retired
// it (Ruling R26). Freshness requires a trusted recent header, against which
// a re-anchor proves the key record the chain holds.
func VerifyHeaderWith(b *Bundle, trusted *TrustedHeader, height int64, opts Options) (*types.Header, error) {
	if b == nil {
		return nil, malformed("nil bundle")
	}
	if height < 1 {
		return nil, malformed("height %d is not positive", height)
	}
	if opts.ChainID == "" {
		return nil, malformed("no chain id is pinned")
	}
	if b.ChainID != opts.ChainID {
		return nil, fmt.Errorf("%w: %q, pinned %q", ErrChainID, b.ChainID, opts.ChainID)
	}
	if len(b.Headers) > MaxHeaders || len(b.Certificates) > MaxCertificates ||
		len(b.Rotations) > MaxRotations || len(b.Reanchors) > MaxReanchors {
		return nil, malformed("bundle exceeds its bounds")
	}
	if opts.TrustingPeriod <= 0 || opts.MaxClockDrift < 0 {
		return nil, malformed("invalid light client options")
	}
	if opts.EpochLength == 0 {
		return nil, malformed("no epoch length is pinned")
	}
	if opts.TrustEffectiveEpoch == nil {
		return nil, malformed("no genesis key epoch is pinned")
	}
	if len(b.Reanchors) > 0 && trusted == nil {
		return nil, ErrNoTrustedHeader
	}
	trustKey, err := decodeHex("trust key", b.TrustKeyHex)
	if err != nil {
		return nil, err
	}
	if len(trustKey) != tower.PublicKeyBytes {
		return nil, malformed("trust key is %d bytes, want %d", len(trustKey), tower.PublicKeyBytes)
	}
	// Bind every certificate's epoch to its height before any key is chosen.
	certificates, err := decodeCertificates(b, opts.EpochLength)
	if err != nil {
		return nil, err
	}
	windows, err := keySchedule(b, trustKey, trusted, opts)
	if err != nil {
		return nil, err
	}
	certificate, err := certifiedAtOrAbove(b.ChainID, certificates, windows, height)
	if err != nil {
		return nil, err
	}
	return chainBack(b, certificate, height)
}

// Kinds of key window, in the order they take effect at the same epoch: a
// rotation never ties its predecessor, while a re-anchor may replace a key
// at that key's own first epoch.
const (
	kindGenesis = iota
	kindRotation
	kindReanchor
)

// window is the epochs [from, end) a key certifies; end is MaxUint64 when
// nothing follows.
type window struct {
	kind     int
	key      []byte
	id       [32]byte
	from     uint64
	end      uint64
	order    int64 // a re-anchor's state height, ordering re-anchors that tie
	rotation *tower.Rotation
	pending  *PendingKey // a re-anchor's proven pending key
	floor    uint64      // a re-anchor's proven floor epoch
}

func keySchedule(b *Bundle, trustKey []byte, trusted *TrustedHeader, opts Options) ([]*window, error) {
	windows := []*window{{kind: kindGenesis, key: trustKey, id: tower.KeyID(trustKey),
		from: *opts.TrustEffectiveEpoch, end: math.MaxUint64}}
	for i, s := range b.Rotations {
		raw, err := decodeHex("rotation", s)
		if err != nil {
			return nil, err
		}
		r, err := tower.DecodeRotation(raw)
		if err != nil {
			return nil, malformed("rotation %d: %v", i, err)
		}
		windows = append(windows, &window{kind: kindRotation, key: r.NewKey, id: tower.KeyID(r.NewKey),
			from: r.EffectiveEpoch, end: math.MaxUint64, rotation: &r})
	}
	if len(b.Reanchors) > 0 {
		anchor, err := decodeTrusted(b.ChainID, trusted)
		if err != nil {
			return nil, err
		}
		for i := range b.Reanchors {
			record, err := verifyReanchor(b.ChainID, &b.Reanchors[i], anchor, opts)
			if err != nil {
				return nil, fmt.Errorf("re-anchor %d: %w", i, err)
			}
			w := &window{kind: kindReanchor, key: record.Current, id: tower.KeyID(record.Current),
				from: record.CurrentEffectiveEpoch, end: math.MaxUint64, order: b.Reanchors[i].Height,
				floor: record.FloorEpoch}
			// The chain picks the pending key from its first epoch on.
			if record.Pending != nil {
				w.end, w.pending = record.Pending.EffectiveEpoch, record.Pending
			}
			windows = append(windows, w)
		}
	}
	sort.SliceStable(windows, func(i, j int) bool {
		a, c := windows[i], windows[j]
		if a.from != c.from {
			return a.from < c.from
		}
		if a.kind != c.kind {
			return a.kind < c.kind
		}
		return a.order < c.order
	})
	if windows[0].kind != kindGenesis {
		return nil, fmt.Errorf("%w: a key takes effect before the genesis key", ErrKeySchedule)
	}
	seen := map[[32]byte]bool{windows[0].id: true}
	for i := 1; i < len(windows); i++ {
		prev, w := windows[i-1], windows[i]
		// Ruling R11: a key is used once.
		if seen[w.id] {
			return nil, fmt.Errorf("%w: key %x is used twice", ErrKeySchedule, w.id[:8])
		}
		seen[w.id] = true
		if w.kind == kindRotation {
			if w.from <= prev.from {
				return nil, fmt.Errorf("%w: rotation to %x does not move past epoch %d", ErrKeySchedule, w.id[:8], prev.from)
			}
			if w.rotation.SignerKeyID != prev.id {
				return nil, fmt.Errorf("%w: rotation to %x is not by the key in force before it", ErrKeySchedule, w.id[:8])
			}
			// After a re-anchor proven with a pending key, the next rotation
			// is the one that key record holds.
			if p := prev.pending; p != nil && (w.id != tower.KeyID(p.Key) || w.from != p.EffectiveEpoch) {
				return nil, fmt.Errorf("%w: rotation to %x is not the proven pending key", ErrKeySchedule, w.id[:8])
			}
			msg, err := tower.RotationMessage(b.ChainID, *w.rotation)
			if err != nil {
				return nil, malformed("rotation: %v", err)
			}
			if err = tower.Verify(prev.key, msg, w.rotation.Signature); err != nil {
				return nil, fmt.Errorf("%w: rotation to %x: %v", ErrSignature, w.id[:8], err)
			}
		}
		prev.end = min(prev.end, w.from)
	}
	// Ruling R28: a re-anchor ends every key before it at its floor, the
	// first epoch the chain no longer accepted them for. The floor is written
	// once by the re-anchor, so no later proof of the record moves it.
	for i, w := range windows {
		if w.kind != kindReanchor {
			continue
		}
		for _, earlier := range windows[:i] {
			earlier.end = min(earlier.end, w.floor)
		}
	}
	return windows, nil
}

// covering is the window whose epochs include epoch, or nil.
func covering(windows []*window, epoch uint64) *window {
	for i := len(windows) - 1; i >= 0; i-- {
		if w := windows[i]; w.from <= epoch {
			if epoch < w.end {
				return w
			}
			return nil
		}
	}
	return nil
}

// decodeCertificates decodes the certificates and checks that each is of
// block epoch*epochLength, as the chain admits them (tower_execution.rs), and
// that they run in strictly increasing epoch order.
func decodeCertificates(b *Bundle, epochLength uint64) ([]tower.Certificate, error) {
	out := make([]tower.Certificate, 0, len(b.Certificates))
	for i, s := range b.Certificates {
		raw, err := decodeHex("certificate", s)
		if err != nil {
			return nil, err
		}
		c, err := tower.DecodeCertificate(raw)
		if err != nil {
			return nil, malformed("certificate %d: %v", i, err)
		}
		hi, block := bits.Mul64(c.Epoch, epochLength)
		if hi != 0 || block != c.Height {
			return nil, fmt.Errorf("%w: certificate %d is for epoch %d at height %d, not epoch times %d",
				ErrCertificateHeight, i, c.Epoch, c.Height, epochLength)
		}
		if c.Height == 0 || c.Height > math.MaxInt64 {
			return nil, malformed("certificate %d: height %d", i, c.Height)
		}
		if i > 0 && c.Epoch <= out[i-1].Epoch {
			return nil, malformed("certificates are not in strictly increasing epoch order")
		}
		out = append(out, c)
	}
	return out, nil
}

// certifiedAtOrAbove checks every certificate's key and signature and
// returns the first at or above height.
func certifiedAtOrAbove(chainID string, certificates []tower.Certificate, windows []*window, height int64) (*tower.Certificate, error) {
	var chosen *tower.Certificate
	for i := range certificates {
		c := certificates[i]
		w := covering(windows, c.Epoch)
		if w == nil || w.id != c.KeyID {
			return nil, fmt.Errorf("%w: certificate for epoch %d is not by the key in force", ErrKeySchedule, c.Epoch)
		}
		msg, err := tower.CertificateMessage(chainID, c)
		if err != nil {
			return nil, malformed("certificate: %v", err)
		}
		if err = tower.Verify(w.key, msg, c.Signature); err != nil {
			return nil, fmt.Errorf("%w: certificate for epoch %d: %v", ErrSignature, c.Epoch, err)
		}
		if chosen == nil && int64(c.Height) >= height {
			chosen = &c
		}
	}
	if chosen == nil {
		return nil, ErrNoCertificate
	}
	return chosen, nil
}

// chainBack returns the header at height, linked by LastBlockID hashes to the
// certified block.
func chainBack(b *Bundle, c *tower.Certificate, height int64) (*types.Header, error) {
	entries := make(map[int64]string, len(b.Headers))
	for _, e := range b.Headers {
		if e.Height < 1 {
			return nil, malformed("header entry height %d", e.Height)
		}
		if _, dup := entries[e.Height]; dup {
			return nil, malformed("two headers at height %d", e.Height)
		}
		entries[e.Height] = e.HeaderProtoHex
	}
	load := func(h int64) (*types.Header, []byte, error) {
		s, ok := entries[h]
		if !ok {
			return nil, nil, fmt.Errorf("%w: header %d is missing", ErrHashChain, h)
		}
		header, err := DecodeHeader(s)
		if err != nil {
			return nil, nil, err
		}
		if header.Height != h || header.ChainID != b.ChainID {
			return nil, nil, fmt.Errorf("%w: header entry %d is block %d of %q", ErrHashChain, h, header.Height, header.ChainID)
		}
		hash := header.Hash()
		if len(hash) != tmhash.Size {
			return nil, nil, fmt.Errorf("%w: header %d has no hash", ErrHashChain, h)
		}
		return header, hash, nil
	}
	current, hash, err := load(int64(c.Height))
	if err != nil {
		return nil, err
	}
	if !bytes.Equal(hash, c.BlockHash[:]) {
		return nil, fmt.Errorf("%w: header %d is not the certified block", ErrHashChain, c.Height)
	}
	for h := int64(c.Height); h > height; h-- {
		prev, prevHash, err := load(h - 1)
		if err != nil {
			return nil, err
		}
		if !bytes.Equal(current.LastBlockID.Hash, prevHash) {
			return nil, fmt.Errorf("%w: header %d does not follow header %d", ErrHashChain, h, h-1)
		}
		current = prev
	}
	return current, nil
}

// trustedState is a decoded trusted header with its validator set.
type trustedState struct {
	header *types.SignedHeader
	vals   *types.ValidatorSet
}

func decodeTrusted(chainID string, t *TrustedHeader) (*trustedState, error) {
	header, err := DecodeHeader(t.HeaderProtoHex)
	if err != nil {
		return nil, fmt.Errorf("%w: trusted header: %w", ErrReanchor, err)
	}
	vals, err := decodeValidatorSet(t.ValidatorSetProtoHex)
	if err != nil {
		return nil, fmt.Errorf("%w: trusted validators: %w", ErrReanchor, err)
	}
	switch {
	case header.ChainID != chainID:
		return nil, fmt.Errorf("%w: trusted header is of chain %q", ErrReanchor, header.ChainID)
	case header.Height != t.Height:
		return nil, fmt.Errorf("%w: trusted header is block %d, not %d", ErrReanchor, header.Height, t.Height)
	case !bytes.Equal(vals.Hash(), header.ValidatorsHash):
		return nil, fmt.Errorf("%w: trusted validator set is not the trusted header's", ErrReanchor)
	case t.TrustedAt.IsZero():
		return nil, fmt.Errorf("%w: trusted header has no trust time", ErrReanchor)
	}
	return &trustedState{header: &types.SignedHeader{Header: header}, vals: vals}, nil
}

// verifyReanchor walks the light blocks from the trusted header to r.Height+1
// and returns the key record proven to that header's application hash. The
// application hash in header H+1 is the state's after block H.
func verifyReanchor(chainID string, r *Reanchor, trusted *trustedState, opts Options) (*CommitteeKeyRecord, error) {
	if r.Height < 1 || r.Height == math.MaxInt64 {
		return nil, malformed("re-anchor height %d", r.Height)
	}
	target := r.Height + 1
	if trusted.header.Height >= target {
		return nil, fmt.Errorf("%w: trusted header %d is not below %d", ErrReanchor, trusted.header.Height, target)
	}
	if len(r.LightBlocksProtoHex) == 0 || len(r.LightBlocksProtoHex) > MaxLightBlocksPerAnchor {
		return nil, fmt.Errorf("%w: %d light blocks", ErrReanchor, len(r.LightBlocksProtoHex))
	}
	now := time.Now()
	verified, vals := trusted.header, trusted.vals
	for _, s := range r.LightBlocksProtoHex {
		lb, err := DecodeLightBlock(chainID, s)
		if err != nil {
			return nil, fmt.Errorf("%w: %w", ErrReanchor, err)
		}
		if lb.Height <= verified.Height || lb.Height > target {
			return nil, fmt.Errorf("%w: light block %d after %d, toward %d", ErrReanchor, lb.Height, verified.Height, target)
		}
		// VerifyAdjacent checks the validator sets link, not the blocks.
		if lb.Height == verified.Height+1 && !bytes.Equal(lb.LastBlockID.Hash, verified.Hash()) {
			return nil, fmt.Errorf("%w: light block %d does not follow block %d", ErrReanchor, lb.Height, verified.Height)
		}
		if err = light.Verify(verified, vals, lb.SignedHeader, lb.ValidatorSet,
			opts.TrustingPeriod, now, opts.MaxClockDrift, light.DefaultTrustLevel); err != nil {
			return nil, fmt.Errorf("%w: light block %d: %w", ErrReanchor, lb.Height, err)
		}
		verified, vals = lb.SignedHeader, lb.ValidatorSet
	}
	if verified.Height != target {
		return nil, fmt.Errorf("%w: light blocks end at %d, not %d", ErrReanchor, verified.Height, target)
	}
	if len(verified.AppHash) != len(Hash32{}) {
		return nil, fmt.Errorf("%w: header %d has no 32-byte application hash", ErrKeyProof, target)
	}
	raw, err := hex.DecodeString(r.KeyProofHex)
	if err != nil {
		return nil, fmt.Errorf("%w: proof is not hex: %w", ErrKeyProof, err)
	}
	view, err := ParseStateProofView(raw)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrKeyProof, err)
	}
	if view.Key != hex.EncodeToString([]byte(KeyRecordKey)) {
		return nil, fmt.Errorf("%w: proof is not of %s", ErrKeyProof, KeyRecordKey)
	}
	if view.Height != uint64(r.Height) {
		return nil, fmt.Errorf("%w: proof is of state %d, not %d", ErrKeyProof, view.Height, r.Height)
	}
	value, err := view.ProvenValue(Hash32(verified.AppHash))
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrKeyProof, err)
	}
	record, err := DecodeCommitteeKeyRecord(value)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrKeyProof, err)
	}
	return record, nil
}
