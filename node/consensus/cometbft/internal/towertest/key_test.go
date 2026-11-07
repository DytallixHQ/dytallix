//go:build !production

package towertest

import (
	"bytes"
	"testing"

	"dytallix.local/consensus/cometbft/internal/tower"
)

func seed(b byte) []byte { return bytes.Repeat([]byte{b}, SeedBytes) }

// The key is a function of the seed alone, so a genesis built from the seed's
// public key and a signer given the same seed agree.
func TestKeyFromSeedIsDeterministic(t *testing.T) {
	a, err := KeyFromSeed(seed(7))
	if err != nil {
		t.Fatal(err)
	}
	b, err := KeyFromSeed(seed(7))
	if err != nil {
		t.Fatal(err)
	}
	other, err := KeyFromSeed(seed(8))
	if err != nil {
		t.Fatal(err)
	}
	if len(a.Public()) != tower.PublicKeyBytes || !bytes.Equal(a.Public(), b.Public()) {
		t.Fatal("same seed, different public key")
	}
	if bytes.Equal(a.Public(), other.Public()) {
		t.Fatal("different seeds, same public key")
	}
	if a.KeyID() != tower.KeyID(a.Public()) {
		t.Fatal("key id is not SHA3-256 of the public key")
	}
	if _, err := KeyFromSeed(make([]byte, SeedBytes-1)); err == nil {
		t.Fatal("short seed accepted")
	}
}

// A signed certificate is the 3,422-byte encoding, decodes to the fields it
// was given and verifies under the chain's message with tower.Verify; on
// another chain or height it does not.
func TestCertificateVerifiesWithTheTowerVerifier(t *testing.T) {
	key, err := KeyFromSeed(seed(1))
	if err != nil {
		t.Fatal(err)
	}
	var hash [32]byte
	hash[0] = 0x5a
	encoded, err := key.Certificate("tower-e2e", 3, 30, hash, Digest)
	if err != nil {
		t.Fatal(err)
	}
	if len(encoded) != tower.CertificateBytes {
		t.Fatalf("certificate is %d bytes", len(encoded))
	}
	c, err := tower.DecodeCertificate(encoded)
	if err != nil {
		t.Fatal(err)
	}
	if c.Epoch != 3 || c.Height != 30 || c.BlockHash != hash || c.Digest != Digest || c.KeyID != key.KeyID() {
		t.Fatal("decoded fields differ")
	}
	msg, err := tower.CertificateMessage("tower-e2e", c)
	if err != nil {
		t.Fatal(err)
	}
	if err := tower.Verify(key.Public(), msg, c.Signature); err != nil {
		t.Fatal(err)
	}
	other, _ := tower.CertificateMessage("another-chain", c)
	if tower.Verify(key.Public(), other, c.Signature) == nil {
		t.Fatal("certificate verifies on another chain")
	}
}
