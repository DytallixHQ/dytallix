// Package towerlight verifies an old header of a Tower chain from a bundle of
// checkpoint certificates, committee rotations, headers and, when the
// committee key was re-anchored by governance, light blocks and a state proof
// of the key record (Towers plan 1, Task 9).
//
// Nothing in a bundle is trusted on its own. The verifier pins the chain's
// genesis committee key (TrustKeyHex, which the caller must compare with a
// key it holds) and, for a re-anchor, a header it already holds within its
// trusting period (TrustedHeader). Every other piece is checked against them:
// rotations by the key before them, the re-anchored key by a state proof to
// an application hash the light client verified from the trusted header,
// certificates by the key whose window covers their epoch, and headers by
// hash chaining back from a certified block.
package towerlight

import (
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	cmtproto "github.com/cometbft/cometbft/proto/tendermint/types"
	"github.com/cometbft/cometbft/types"
)

// Bounds on what one bundle may hold. A bundle is read whole into memory.
const (
	MaxBundleBytes          = 512 << 20
	MaxHeaders              = 1 << 19
	MaxCertificates         = 1 << 16
	MaxRotations            = 1 << 12
	MaxReanchors            = 16
	MaxLightBlocksPerAnchor = 1 << 10
)

// Bundle is what an exporter hands a light client. Byte fields are hex.
//
// Rotations and Certificates hold the fixed wire encodings (internal/tower).
// Headers hold protobuf-encoded headers, from the target height up to the
// certified height. Reanchors carry what proves a governance re-anchor.
type Bundle struct {
	ChainID      string        `json:"chain_id"`
	TrustKeyHex  string        `json:"trust_key_hex"`
	Rotations    []string      `json:"rotations"`
	Certificates []string      `json:"certificates"`
	Headers      []HeaderEntry `json:"headers"`
	Reanchors    []Reanchor    `json:"reanchors"`
	// EpochLength is the exporter's report of the chain's epoch length, for
	// the operator. The verifier ignores it and uses Options.EpochLength.
	EpochLength uint64 `json:"epoch_length,omitempty"`
}

// HeaderEntry is one protobuf-encoded header.
type HeaderEntry struct {
	Height         int64  `json:"height"`
	HeaderProtoHex string `json:"header_proto_hex"`
}

// Reanchor proves the committee key record at state height Height.
//
// LightBlocksProtoHex holds protobuf-encoded light blocks of strictly
// increasing height, from after the verifier's trusted header up to Height+1,
// whose header commits the application hash of state Height. KeyProofHex is
// the hex of the node's /state/proof/{key} JSON response (protocol-types
// StateProofView) for the key consensus:tower:v1:key at Height.
type Reanchor struct {
	Height              int64    `json:"height"`
	LightBlocksProtoHex []string `json:"light_blocks_proto_hex"`
	KeyProofHex         string   `json:"key_proof_hex"`
}

// TrustedHeader is a header the verifier already holds, with the validator
// set at its height, and when it came to trust it. The trusting period runs
// from the header's time, as in the upstream light client.
type TrustedHeader struct {
	Height               int64     `json:"height"`
	HeaderProtoHex       string    `json:"header_proto_hex"`
	ValidatorSetProtoHex string    `json:"validator_set_proto_hex"`
	TrustedAt            time.Time `json:"trusted_at"`
}

// Errors a verification wraps; test them with errors.Is.
var (
	// ErrMalformed is a bundle or trusted header that does not decode or
	// exceeds a bound.
	ErrMalformed = errors.New("towerlight: malformed input")
	// ErrKeySchedule is a certificate not signed by the key whose window
	// covers its epoch, or a rotation or re-anchor that does not continue the
	// key schedule.
	ErrKeySchedule = errors.New("towerlight: key schedule")
	// ErrChainID is a bundle of a chain other than the pinned one.
	ErrChainID = errors.New("towerlight: bundle is of another chain")
	// ErrSignature is a certificate or rotation whose signature fails.
	ErrSignature = errors.New("towerlight: signature")
	// ErrCertificateHeight is a certificate whose height is not its epoch
	// times the pinned epoch length, or overflows (Ruling R25).
	ErrCertificateHeight = errors.New("towerlight: certificate height is not epoch times epoch length")
	// ErrNoCertificate means no certificate is at or above the target height.
	ErrNoCertificate = errors.New("towerlight: no certificate at or above the target height")
	// ErrHashChain is a header missing from, or breaking, the chain from the
	// certified block back to the target.
	ErrHashChain = errors.New("towerlight: header hash chain")
	// ErrNoTrustedHeader is a bundle with a re-anchor and no trusted header.
	ErrNoTrustedHeader = errors.New("towerlight: a re-anchor requires a trusted header")
	// ErrReanchor is a re-anchor whose light blocks do not verify from the
	// trusted header.
	ErrReanchor = errors.New("towerlight: re-anchor light blocks")
	// ErrKeyProof is a key record proof that does not verify to the
	// application hash of the verified header, or a record that does not
	// decode.
	ErrKeyProof = errors.New("towerlight: committee key proof")
)

func malformed(format string, args ...any) error {
	return fmt.Errorf("%w: %s", ErrMalformed, fmt.Sprintf(format, args...))
}

func decodeHex(what, s string) ([]byte, error) {
	b, err := hex.DecodeString(s)
	if err != nil {
		return nil, malformed("%s is not hex: %v", what, err)
	}
	return b, nil
}

// DecodeHeader decodes a protobuf-encoded header and checks its form.
func DecodeHeader(s string) (*types.Header, error) {
	raw, err := decodeHex("header", s)
	if err != nil {
		return nil, err
	}
	var pb cmtproto.Header
	if err = pb.Unmarshal(raw); err != nil {
		return nil, malformed("header: %v", err)
	}
	h, err := types.HeaderFromProto(&pb)
	if err != nil {
		return nil, malformed("header: %v", err)
	}
	if err = h.ValidateBasic(); err != nil {
		return nil, malformed("header: %v", err)
	}
	return &h, nil
}

// EncodeHeader is the hex protobuf encoding DecodeHeader reads.
func EncodeHeader(h *types.Header) (string, error) {
	raw, err := h.ToProto().Marshal()
	if err != nil {
		return "", err
	}
	return hex.EncodeToString(raw), nil
}

// DecodeLightBlock decodes a protobuf-encoded light block of chainID and
// checks its form.
func DecodeLightBlock(chainID, s string) (*types.LightBlock, error) {
	raw, err := decodeHex("light block", s)
	if err != nil {
		return nil, err
	}
	var pb cmtproto.LightBlock
	if err = pb.Unmarshal(raw); err != nil {
		return nil, malformed("light block: %v", err)
	}
	lb, err := types.LightBlockFromProto(&pb)
	if err != nil {
		return nil, malformed("light block: %v", err)
	}
	if err = lb.ValidateBasic(chainID); err != nil {
		return nil, malformed("light block %d: %v", lb.Height, err)
	}
	return lb, nil
}

// EncodeLightBlock is the hex protobuf encoding DecodeLightBlock reads.
func EncodeLightBlock(lb *types.LightBlock) (string, error) {
	pb, err := lb.ToProto()
	if err != nil {
		return "", err
	}
	raw, err := pb.Marshal()
	if err != nil {
		return "", err
	}
	return hex.EncodeToString(raw), nil
}

// EncodeValidatorSet is the hex protobuf encoding a TrustedHeader holds.
func EncodeValidatorSet(vals *types.ValidatorSet) (string, error) {
	pb, err := vals.ToProto()
	if err != nil {
		return "", err
	}
	raw, err := pb.Marshal()
	if err != nil {
		return "", err
	}
	return hex.EncodeToString(raw), nil
}

func decodeValidatorSet(s string) (*types.ValidatorSet, error) {
	raw, err := decodeHex("validator set", s)
	if err != nil {
		return nil, err
	}
	var pb cmtproto.ValidatorSet
	if err = pb.Unmarshal(raw); err != nil {
		return nil, malformed("validator set: %v", err)
	}
	vals, err := types.ValidatorSetFromProto(&pb)
	if err != nil {
		return nil, malformed("validator set: %v", err)
	}
	return vals, nil
}
