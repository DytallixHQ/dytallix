// Package tower decodes and verifies Tower checkpoint certificates and committee
// rotations, and encodes certificates. It mirrors
// crates/protocol-types/src/tower.rs byte for byte; the shared vectors in
// crates/protocol-types/testdata/tower_vectors.json keep the two
// implementations aligned.
//
// Encodings are fixed width, fields in declared order, integers u64 big-endian:
//   - certificate (3,422 B): version u8, epoch, height, block_hash[32],
//     digest[32], key_id[32], signature[3,309].
//   - rotation (5,302 B): version u8, effective_epoch, new_key[1,952],
//     signer_key_id[32], signature[3,309].
//
// The digest is 32 opaque bytes. A chain id is signed as a u16 big-endian
// length then its UTF-8 bytes. Signatures are pure ML-DSA-65 (FIPS 204) with an
// empty context string.
package tower

import (
	"crypto/sha3"
	"encoding/binary"
	"errors"

	"github.com/cloudflare/circl/sign/mldsa/mldsa65"
)

// Domain prefixes of the signed messages.
const (
	CertificateDomain = "dytallix/checkpoint-certificate/v1"
	RotationDomain    = "dytallix/committee-rotation/v1"
)

// Fixed sizes.
const (
	PublicKeyBytes   = mldsa65.PublicKeySize // 1,952
	SignatureBytes   = mldsa65.SignatureSize // 3,309
	CertificateBytes = 1 + 8 + 8 + 32 + 32 + 32 + SignatureBytes
	RotationBytes    = 1 + 8 + PublicKeyBytes + 32 + SignatureBytes
)

// version is the only wire version.
const version = 1

var (
	ErrLength          = errors.New("tower wire: wrong length")
	ErrVersion         = errors.New("tower wire: unknown version")
	ErrChainID         = errors.New("tower wire: chain id longer than 65535 bytes")
	ErrKeyLength       = errors.New("tower: wrong public key length")
	ErrSignatureLength = errors.New("tower: wrong signature length")
	ErrInvalid         = errors.New("tower: invalid signature")
)

// Certificate is a decoded checkpoint certificate.
type Certificate struct {
	Version   uint8
	Epoch     uint64
	Height    uint64
	BlockHash [32]byte
	Digest    [32]byte
	KeyID     [32]byte
	Signature []byte
}

// Rotation is a decoded committee rotation.
type Rotation struct {
	Version        uint8
	EffectiveEpoch uint64
	NewKey         []byte
	SignerKeyID    [32]byte
	Signature      []byte
}

// KeyID is SHA3-256 of the public key.
func KeyID(pub []byte) [32]byte {
	return sha3.Sum256(pub)
}

// DecodeCertificate decodes the exact fixed-length certificate encoding.
func DecodeCertificate(b []byte) (Certificate, error) {
	if len(b) != CertificateBytes {
		return Certificate{}, ErrLength
	}
	if b[0] != version {
		return Certificate{}, ErrVersion
	}
	c := Certificate{
		Version:   b[0],
		Epoch:     binary.BigEndian.Uint64(b[1:9]),
		Height:    binary.BigEndian.Uint64(b[9:17]),
		Signature: append([]byte(nil), b[113:]...),
	}
	copy(c.BlockHash[:], b[17:49])
	copy(c.Digest[:], b[49:81])
	copy(c.KeyID[:], b[81:113])
	return c, nil
}

// EncodeCertificate is the fixed-length encoding DecodeCertificate reads. It
// refuses an unknown version or a signature of the wrong length.
func EncodeCertificate(c Certificate) ([]byte, error) {
	if c.Version != version {
		return nil, ErrVersion
	}
	if len(c.Signature) != SignatureBytes {
		return nil, ErrSignatureLength
	}
	out := make([]byte, 0, CertificateBytes)
	out = append(out, c.Version)
	out = binary.BigEndian.AppendUint64(out, c.Epoch)
	out = binary.BigEndian.AppendUint64(out, c.Height)
	out = append(out, c.BlockHash[:]...)
	out = append(out, c.Digest[:]...)
	out = append(out, c.KeyID[:]...)
	return append(out, c.Signature...), nil
}

// DecodeRotation decodes the exact fixed-length rotation encoding.
func DecodeRotation(b []byte) (Rotation, error) {
	if len(b) != RotationBytes {
		return Rotation{}, ErrLength
	}
	if b[0] != version {
		return Rotation{}, ErrVersion
	}
	keyEnd := 9 + PublicKeyBytes
	r := Rotation{
		Version:        b[0],
		EffectiveEpoch: binary.BigEndian.Uint64(b[1:9]),
		NewKey:         append([]byte(nil), b[9:keyEnd]...),
		Signature:      append([]byte(nil), b[keyEnd+32:]...),
	}
	copy(r.SignerKeyID[:], b[keyEnd:keyEnd+32])
	return r, nil
}

// messagePrefix is domain, u16be chain id length, chain id bytes.
func messagePrefix(domain, chainID string, extra int) ([]byte, error) {
	if len(chainID) > 0xffff {
		return nil, ErrChainID
	}
	out := make([]byte, 0, len(domain)+2+len(chainID)+extra)
	out = append(out, domain...)
	out = binary.BigEndian.AppendUint16(out, uint16(len(chainID)))
	return append(out, chainID...), nil
}

// CertificateMessage is the signed message:
// CertificateDomain || len16(chain_id) || chain_id || epoch || height ||
// block_hash || digest.
func CertificateMessage(chainID string, c Certificate) ([]byte, error) {
	out, err := messagePrefix(CertificateDomain, chainID, 8+8+32+32)
	if err != nil {
		return nil, err
	}
	out = binary.BigEndian.AppendUint64(out, c.Epoch)
	out = binary.BigEndian.AppendUint64(out, c.Height)
	out = append(out, c.BlockHash[:]...)
	return append(out, c.Digest[:]...), nil
}

// RotationMessage is the signed message:
// RotationDomain || len16(chain_id) || chain_id || effective_epoch || new_key.
func RotationMessage(chainID string, r Rotation) ([]byte, error) {
	out, err := messagePrefix(RotationDomain, chainID, 8+len(r.NewKey))
	if err != nil {
		return nil, err
	}
	out = binary.BigEndian.AppendUint64(out, r.EffectiveEpoch)
	return append(out, r.NewKey...), nil
}

// Verify checks an ML-DSA-65 signature over msg with an empty context.
func Verify(pub, msg, sig []byte) error {
	if len(pub) != PublicKeyBytes {
		return ErrKeyLength
	}
	if len(sig) != SignatureBytes {
		return ErrSignatureLength
	}
	var pk mldsa65.PublicKey
	if err := pk.UnmarshalBinary(pub); err != nil {
		return ErrKeyLength
	}
	if !mldsa65.Verify(&pk, msg, nil, sig) {
		return ErrInvalid
	}
	return nil
}
