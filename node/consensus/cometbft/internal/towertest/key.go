//go:build !production

// Package towertest is test infrastructure for the checkpoint tower: a
// single-key committee for local end-to-end runs. Nothing here ships in a
// release; the key comes from a seed given on the command line.
package towertest

import (
	"errors"

	"dytallix.local/consensus/cometbft/internal/tower"

	"github.com/cloudflare/circl/sign/mldsa/mldsa65"
)

// SeedBytes is the ML-DSA-65 key generation seed length.
const SeedBytes = mldsa65.SeedSize

// Digest is the 32 opaque bytes the test certifier puts in every certificate.
var Digest = [32]byte{
	0xab, 0xab, 0xab, 0xab, 0xab, 0xab, 0xab, 0xab, 0xab, 0xab, 0xab, 0xab, 0xab, 0xab, 0xab, 0xab,
	0xab, 0xab, 0xab, 0xab, 0xab, 0xab, 0xab, 0xab, 0xab, 0xab, 0xab, 0xab, 0xab, 0xab, 0xab, 0xab,
}

// Key is a committee key derived from a seed.
type Key struct {
	public  []byte
	private *mldsa65.PrivateKey
}

// KeyFromSeed derives the ML-DSA-65 key pair for seed.
func KeyFromSeed(seed []byte) (*Key, error) {
	if len(seed) != SeedBytes {
		return nil, errors.New("towertest: the seed is 32 bytes")
	}
	var s [SeedBytes]byte
	copy(s[:], seed)
	public, private := mldsa65.NewKeyFromSeed(&s)
	return &Key{public: public.Bytes(), private: private}, nil
}

// Public returns the 1,952-byte public key.
func (k *Key) Public() []byte { return append([]byte(nil), k.public...) }

// KeyID returns SHA3-256 of the public key.
func (k *Key) KeyID() [32]byte { return tower.KeyID(k.public) }

// Certificate signs the checkpoint (epoch, height, blockHash, digest) for
// chainID, pure ML-DSA-65 with an empty context, and returns the fixed
// encoding. It verifies its own signature before returning.
func (k *Key) Certificate(chainID string, epoch, height uint64, blockHash, digest [32]byte) ([]byte, error) {
	c := tower.Certificate{Version: 1, Epoch: epoch, Height: height, BlockHash: blockHash, Digest: digest, KeyID: k.KeyID()}
	msg, err := tower.CertificateMessage(chainID, c)
	if err != nil {
		return nil, err
	}
	c.Signature = make([]byte, tower.SignatureBytes)
	if err := mldsa65.SignTo(k.private, msg, nil, false, c.Signature); err != nil {
		return nil, err
	}
	if err := tower.Verify(k.public, msg, c.Signature); err != nil {
		return nil, err
	}
	return tower.EncodeCertificate(c)
}
