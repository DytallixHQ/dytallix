// Package towerprune defines the compact form a pruned block takes in the
// tower archive, and the archive that stores it.
//
// A CommitSig carries a 3,309 B ML-DSA-65 signature. The pruned form keeps
// the signature's Merkle leaf hash instead, 32 B, so the block's
// LastCommitHash still recomputes (mode leaf_hashes). Under drop_commits the
// commit is dropped entirely and only DataHash and EvidenceHash can be
// checked against the header.
package towerprune

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"math/bits"

	cmtproto "github.com/cometbft/cometbft/proto/tendermint/types"
	"github.com/cometbft/cometbft/types"
)

// Mode is the signature pruning mode.
type Mode string

const (
	// ModeOff keeps full blocks. It is not an archive or build mode.
	ModeOff Mode = "off"
	// ModeLeafHashes keeps one Merkle leaf hash per commit signature.
	ModeLeafHashes Mode = "leaf_hashes"
	// ModeDropCommits drops the last commit.
	ModeDropCommits Mode = "drop_commits"
)

// ParseMode parses a --tower-signature-pruning value.
func ParseMode(s string) (Mode, error) {
	switch m := Mode(s); m {
	case ModeOff, ModeLeafHashes, ModeDropCommits:
		return m, nil
	}
	return "", fmt.Errorf("towerprune: unknown signature pruning mode %q (want off, leaf_hashes or drop_commits)", s)
}

// PrunedCommitSig is a CommitSig without its signature. TimestampUnixNano is 0
// for a zero timestamp (an absent signature). The leaf hash alone is what the
// commit root depends on.
type PrunedCommitSig struct {
	Flag              uint8
	Address           []byte
	TimestampUnixNano int64
	LeafHash          [32]byte
}

// The JSON form uses short keys and base64 for the leaf hash: with the
// default array-of-numbers encoding a leaf hash alone is over 100 B.
type prunedCommitSigJSON struct {
	Flag              uint8  `json:"f"`
	Address           []byte `json:"a"`
	TimestampUnixNano int64  `json:"t"`
	LeafHash          []byte `json:"h"`
}

// MarshalJSON implements json.Marshaler.
func (s PrunedCommitSig) MarshalJSON() ([]byte, error) {
	return json.Marshal(prunedCommitSigJSON{s.Flag, s.Address, s.TimestampUnixNano, s.LeafHash[:]})
}

// UnmarshalJSON implements json.Unmarshaler.
func (s *PrunedCommitSig) UnmarshalJSON(raw []byte) error {
	var j prunedCommitSigJSON
	if err := json.Unmarshal(raw, &j); err != nil {
		return err
	}
	if len(j.LeafHash) != len(s.LeafHash) {
		return fmt.Errorf("towerprune: leaf hash is %d bytes, want %d", len(j.LeafHash), len(s.LeafHash))
	}
	s.Flag, s.Address, s.TimestampUnixNano = j.Flag, j.Address, j.TimestampUnixNano
	copy(s.LeafHash[:], j.LeafHash)
	return nil
}

// PrunedBlock is a block with its last commit reduced or dropped.
//
// HeaderProto, DataProto and EvidenceProto are the protobuf encodings of the
// block's header, data and evidence list. LastCommit is nil under
// drop_commits; under leaf_hashes it is never nil, though it is empty at the
// first height (where the header carries an empty or nil LastCommitHash).
type PrunedBlock struct {
	Height        int64             `json:"height"`
	HeaderProto   []byte            `json:"header"`
	DataProto     []byte            `json:"data"`
	EvidenceProto []byte            `json:"evidence"`
	LastCommit    []PrunedCommitSig `json:"last_commit"`
}

var leafPrefix = []byte{0x00}

func commitSigLeafHash(cs *types.CommitSig) ([32]byte, error) {
	bz, err := cs.ToProto().Marshal()
	if err != nil {
		return [32]byte{}, err
	}
	h := sha256.New()
	h.Write(leafPrefix)
	h.Write(bz)
	return [32]byte(h.Sum(nil)), nil
}

// BuildPrunedBlock reduces b to its pruned form under mode, which must be
// leaf_hashes or drop_commits.
func BuildPrunedBlock(b *types.Block, mode Mode) (*PrunedBlock, error) {
	if b == nil {
		return nil, errors.New("towerprune: nil block")
	}
	if mode != ModeLeafHashes && mode != ModeDropCommits {
		return nil, fmt.Errorf("towerprune: cannot build a pruned block under mode %q", mode)
	}
	header, err := b.Header.ToProto().Marshal()
	if err != nil {
		return nil, fmt.Errorf("towerprune: header: %w", err)
	}
	data := b.Data.ToProto()
	dataBz, err := data.Marshal()
	if err != nil {
		return nil, fmt.Errorf("towerprune: data: %w", err)
	}
	evidence, err := b.Evidence.ToProto()
	if err != nil {
		return nil, fmt.Errorf("towerprune: evidence: %w", err)
	}
	evidenceBz, err := evidence.Marshal()
	if err != nil {
		return nil, fmt.Errorf("towerprune: evidence: %w", err)
	}
	p := &PrunedBlock{Height: b.Height, HeaderProto: header, DataProto: dataBz, EvidenceProto: evidenceBz}
	if mode == ModeDropCommits {
		return p, nil
	}
	p.LastCommit = []PrunedCommitSig{}
	if b.LastCommit == nil {
		return p, nil
	}
	for i := range b.LastCommit.Signatures {
		cs := &b.LastCommit.Signatures[i]
		leaf, err := commitSigLeafHash(cs)
		if err != nil {
			return nil, fmt.Errorf("towerprune: commit signature %d: %w", i, err)
		}
		var nanos int64
		if !cs.Timestamp.IsZero() {
			nanos = cs.Timestamp.UnixNano()
		}
		p.LastCommit = append(p.LastCommit, PrunedCommitSig{
			Flag:              uint8(cs.BlockIDFlag),
			Address:           cs.ValidatorAddress,
			TimestampUnixNano: nanos,
			LeafHash:          leaf,
		})
	}
	return p, nil
}

// LastCommitRoot rebuilds the commit's Merkle root from its leaf hashes, as
// crypto/merkle.HashFromByteSlices does from the leaves' bytes: the largest
// power of two below the count is the left subtree, inner nodes are
// SHA-256(0x01 || left || right), and no leaves hash to SHA-256 of nothing.
func LastCommitRoot(sigs []PrunedCommitSig) []byte {
	if len(sigs) == 0 {
		empty := sha256.Sum256(nil)
		return empty[:]
	}
	leaves := make([][]byte, len(sigs))
	for i := range sigs {
		leaves[i] = sigs[i].LeafHash[:]
	}
	return rootOfLeafHashes(leaves)
}

func rootOfLeafHashes(leaves [][]byte) []byte {
	if len(leaves) == 1 {
		return leaves[0]
	}
	k := 1 << (bits.Len(uint(len(leaves)-1)) - 1)
	left, right := rootOfLeafHashes(leaves[:k]), rootOfLeafHashes(leaves[k:])
	h := sha256.New()
	h.Write([]byte{0x01})
	h.Write(left)
	h.Write(right)
	return h.Sum(nil)
}

// VerifyAgainstHeader checks the block against its own header: the height,
// DataHash and EvidenceHash, and, when LastCommit is present (leaf_hashes),
// LastCommitHash. A nil LastCommit (drop_commits) skips the commit check, so
// the header's LastCommitHash is then only as good as the chain of LastBlockIDs
// the caller verifies. An empty commit list verifies only for a chain's first
// block (zero LastBlockID), whose LastCommitHash is then empty or the empty
// root; any later block needs a non-empty list matching a non-empty hash.
func (p *PrunedBlock) VerifyAgainstHeader() error {
	if p == nil {
		return errors.New("towerprune: nil pruned block")
	}
	var header cmtproto.Header
	if err := header.Unmarshal(p.HeaderProto); err != nil {
		return fmt.Errorf("towerprune: header: %w", err)
	}
	if header.Height != p.Height {
		return fmt.Errorf("towerprune: block height %d, header height %d", p.Height, header.Height)
	}

	var dataProto cmtproto.Data
	if err := dataProto.Unmarshal(p.DataProto); err != nil {
		return fmt.Errorf("towerprune: data: %w", err)
	}
	data, err := types.DataFromProto(&dataProto)
	if err != nil {
		return fmt.Errorf("towerprune: data: %w", err)
	}
	if got := data.Hash(); !bytes.Equal(got, header.DataHash) {
		return fmt.Errorf("towerprune: data hash %X, header has %X", []byte(got), header.DataHash)
	}

	var evidenceProto cmtproto.EvidenceList
	if err = evidenceProto.Unmarshal(p.EvidenceProto); err != nil {
		return fmt.Errorf("towerprune: evidence: %w", err)
	}
	var evidence types.EvidenceData
	if err = evidence.FromProto(&evidenceProto); err != nil {
		return fmt.Errorf("towerprune: evidence: %w", err)
	}
	if got := evidence.Hash(); !bytes.Equal(got, header.EvidenceHash) {
		return fmt.Errorf("towerprune: evidence hash %X, header has %X", []byte(got), header.EvidenceHash)
	}

	if p.LastCommit == nil {
		return nil
	}
	lastBlockID, err := types.BlockIDFromProto(&header.LastBlockId)
	if err != nil {
		return fmt.Errorf("towerprune: header last block id: %w", err)
	}
	// Only a chain's first block has no previous block, and so no previous
	// commit. CometBFT recognises it by the zero LastBlockID, which also covers
	// an initial height above 1.
	first := lastBlockID.IsZero()
	root := LastCommitRoot(p.LastCommit)
	if len(p.LastCommit) == 0 {
		if !first {
			return fmt.Errorf("towerprune: block %d follows block %X but has no last commit", p.Height, lastBlockID.Hash)
		}
		// The first block's header carries an empty hash (no commit) or the
		// empty root (an empty commit).
		if len(header.LastCommitHash) == 0 || bytes.Equal(root, header.LastCommitHash) {
			return nil
		}
		return fmt.Errorf("towerprune: first block has no last commit, header has %X", header.LastCommitHash)
	}
	if len(header.LastCommitHash) == 0 {
		return fmt.Errorf("towerprune: header of block %d has no last commit hash", p.Height)
	}
	if !bytes.Equal(root, header.LastCommitHash) {
		return fmt.Errorf("towerprune: last commit root %X, header has %X", root, header.LastCommitHash)
	}
	return nil
}
