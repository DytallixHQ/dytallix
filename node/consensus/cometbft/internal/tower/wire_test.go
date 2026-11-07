package tower

import (
	"bytes"
	"crypto/sha3"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"os"
	"testing"
)

type vector struct {
	Name         string `json:"name"`
	ChainID      string `json:"chain_id"`
	PublicKeyHex string `json:"public_key_hex"`
	EncodedHex   string `json:"encoded_hex"`
	ExpectValid  bool   `json:"expect_valid"`
}

// TestVectorsFromRust verifies the vectors the Rust implementation wrote, so a
// divergence in encoding, message layout or signature verification fails here.
func TestVectorsFromRust(t *testing.T) {
	raw, err := os.ReadFile("../../../../crates/protocol-types/testdata/tower_vectors.json")
	if err != nil {
		t.Fatal(err)
	}
	var vectors []vector
	if err := json.Unmarshal(raw, &vectors); err != nil {
		t.Fatal(err)
	}
	if len(vectors) != 3 {
		t.Fatalf("expected 3 vectors, got %d", len(vectors))
	}
	for _, v := range vectors {
		t.Run(v.Name, func(t *testing.T) {
			pub, err := hex.DecodeString(v.PublicKeyHex)
			if err != nil {
				t.Fatal(err)
			}
			encoded, err := hex.DecodeString(v.EncodedHex)
			if err != nil {
				t.Fatal(err)
			}
			var msg, sig []byte
			var signer [32]byte
			switch len(encoded) {
			case CertificateBytes:
				c, err := DecodeCertificate(encoded)
				if err != nil {
					t.Fatal(err)
				}
				if msg, err = CertificateMessage(v.ChainID, c); err != nil {
					t.Fatal(err)
				}
				sig, signer = c.Signature, c.KeyID
			case RotationBytes:
				r, err := DecodeRotation(encoded)
				if err != nil {
					t.Fatal(err)
				}
				if msg, err = RotationMessage(v.ChainID, r); err != nil {
					t.Fatal(err)
				}
				sig, signer = r.Signature, r.SignerKeyID
			default:
				t.Fatalf("unexpected encoded length %d", len(encoded))
			}
			if signer != KeyID(pub) {
				t.Fatalf("signer key id does not match the public key")
			}
			if got := Verify(pub, msg, sig) == nil; got != v.ExpectValid {
				t.Fatalf("verify = %v, want %v", got, v.ExpectValid)
			}
		})
	}
}

// TestMessageLayoutMatchesRust reproduces Rust's certificate_message_layout.
func TestMessageLayoutMatchesRust(t *testing.T) {
	c := Certificate{
		Version:   1,
		Epoch:     7,
		Height:    5040,
		BlockHash: [32]byte(bytes.Repeat([]byte{0x11}, 32)),
		Digest:    [32]byte(bytes.Repeat([]byte{0x22}, 32)),
		KeyID:     [32]byte(bytes.Repeat([]byte{0x33}, 32)),
		Signature: bytes.Repeat([]byte{0x44}, SignatureBytes),
	}
	var want []byte
	want = append(want, "dytallix/checkpoint-certificate/v1"...)
	want = append(want, 0x00, 0x0b)
	want = append(want, "dyt-local-1"...)
	want = binary.BigEndian.AppendUint64(want, 7)
	want = binary.BigEndian.AppendUint64(want, 5040)
	want = append(want, bytes.Repeat([]byte{0x11}, 32)...)
	want = append(want, bytes.Repeat([]byte{0x22}, 32)...)
	got, err := CertificateMessage("dyt-local-1", c)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Fatalf("certificate message layout differs:\n got %x\nwant %x", got, want)
	}
}

func TestRotationMessageLayoutMatchesRust(t *testing.T) {
	r := Rotation{
		Version:        1,
		EffectiveEpoch: 9,
		NewKey:         bytes.Repeat([]byte{0x55}, PublicKeyBytes),
		SignerKeyID:    [32]byte(bytes.Repeat([]byte{0x66}, 32)),
		Signature:      bytes.Repeat([]byte{0x77}, SignatureBytes),
	}
	var want []byte
	want = append(want, "dytallix/committee-rotation/v1"...)
	want = append(want, 0x00, 0x0b)
	want = append(want, "dyt-local-1"...)
	want = binary.BigEndian.AppendUint64(want, 9)
	want = append(want, r.NewKey...)
	got, err := RotationMessage("dyt-local-1", r)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Fatalf("rotation message layout differs")
	}
}

func TestChainIDOverU16Rejected(t *testing.T) {
	long := string(bytes.Repeat([]byte{'a'}, 65536))
	if _, err := CertificateMessage(long, Certificate{}); err == nil {
		t.Fatal("certificate accepted a chain id over 65535 bytes")
	}
	if _, err := RotationMessage(long, Rotation{}); err == nil {
		t.Fatal("rotation accepted a chain id over 65535 bytes")
	}
	max := string(bytes.Repeat([]byte{'a'}, 65535))
	if _, err := CertificateMessage(max, Certificate{}); err != nil {
		t.Fatal(err)
	}
}

func TestDecodeRoundTripAndErrors(t *testing.T) {
	c := Certificate{
		Version: 1, Epoch: 7, Height: 5040,
		BlockHash: [32]byte(bytes.Repeat([]byte{0x11}, 32)),
		Digest:    [32]byte(bytes.Repeat([]byte{0x22}, 32)),
		KeyID:     [32]byte(bytes.Repeat([]byte{0x33}, 32)),
		Signature: bytes.Repeat([]byte{0x44}, SignatureBytes),
	}
	enc := encodeCertificate(c)
	if len(enc) != CertificateBytes {
		t.Fatalf("certificate length %d", len(enc))
	}
	back, err := DecodeCertificate(enc)
	if err != nil || back.Epoch != 7 || back.Height != 5040 || back.KeyID != c.KeyID || !bytes.Equal(back.Signature, c.Signature) {
		t.Fatalf("certificate round trip failed: %v", err)
	}
	if _, err := DecodeCertificate(enc[:len(enc)-1]); err == nil {
		t.Fatal("short certificate accepted")
	}
	if _, err := DecodeCertificate(append(bytes.Clone(enc), 0)); err == nil {
		t.Fatal("long certificate accepted")
	}
	bad := bytes.Clone(enc)
	bad[0] = 2
	if _, err := DecodeCertificate(bad); err == nil {
		t.Fatal("unknown certificate version accepted")
	}

	r := Rotation{
		Version: 1, EffectiveEpoch: 9,
		NewKey:      bytes.Repeat([]byte{0x55}, PublicKeyBytes),
		SignerKeyID: [32]byte(bytes.Repeat([]byte{0x66}, 32)),
		Signature:   bytes.Repeat([]byte{0x77}, SignatureBytes),
	}
	renc := encodeRotation(r)
	if len(renc) != RotationBytes {
		t.Fatalf("rotation length %d", len(renc))
	}
	rback, err := DecodeRotation(renc)
	if err != nil || rback.EffectiveEpoch != 9 || !bytes.Equal(rback.NewKey, r.NewKey) || rback.SignerKeyID != r.SignerKeyID || !bytes.Equal(rback.Signature, r.Signature) {
		t.Fatalf("rotation round trip failed: %v", err)
	}
	if _, err := DecodeRotation(renc[:len(renc)-1]); err == nil {
		t.Fatal("short rotation accepted")
	}
	rbad := bytes.Clone(renc)
	rbad[0] = 0
	if _, err := DecodeRotation(rbad); err == nil {
		t.Fatal("unknown rotation version accepted")
	}
}

func TestKeyIDIsSHA3256(t *testing.T) {
	key := make([]byte, PublicKeyBytes)
	if KeyID(key) != sha3.Sum256(key) {
		t.Fatal("key id is not SHA3-256 of the public key")
	}
}

func TestVerifyRejectsBadLengths(t *testing.T) {
	if Verify(make([]byte, PublicKeyBytes-1), []byte("m"), make([]byte, SignatureBytes)) == nil {
		t.Fatal("short key accepted")
	}
	if Verify(make([]byte, PublicKeyBytes), []byte("m"), make([]byte, SignatureBytes-1)) == nil {
		t.Fatal("short signature accepted")
	}
}

// Unchecked encoders, so the tests can also build malformed records.
func encodeCertificate(c Certificate) []byte {
	out := []byte{c.Version}
	out = binary.BigEndian.AppendUint64(out, c.Epoch)
	out = binary.BigEndian.AppendUint64(out, c.Height)
	out = append(out, c.BlockHash[:]...)
	out = append(out, c.Digest[:]...)
	out = append(out, c.KeyID[:]...)
	return append(out, c.Signature...)
}

func encodeRotation(r Rotation) []byte {
	out := []byte{r.Version}
	out = binary.BigEndian.AppendUint64(out, r.EffectiveEpoch)
	out = append(out, r.NewKey...)
	out = append(out, r.SignerKeyID[:]...)
	return append(out, r.Signature...)
}

// EncodeCertificate is DecodeCertificate's inverse: the Rust certificate
// vector round trips byte for byte, and a wrong-sized signature or an
// unknown version is refused rather than encoded.
func TestEncodeCertificateRoundTrip(t *testing.T) {
	raw, err := os.ReadFile("../../../../crates/protocol-types/testdata/tower_vectors.json")
	if err != nil {
		t.Fatal(err)
	}
	var vectors []vector
	if err := json.Unmarshal(raw, &vectors); err != nil {
		t.Fatal(err)
	}
	found := false
	for _, v := range vectors {
		encoded, err := hex.DecodeString(v.EncodedHex)
		if err != nil {
			t.Fatal(err)
		}
		if len(encoded) != CertificateBytes {
			continue
		}
		found = true
		c, err := DecodeCertificate(encoded)
		if err != nil {
			t.Fatal(err)
		}
		again, err := EncodeCertificate(c)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(again, encoded) {
			t.Fatalf("%s: certificate does not round trip", v.Name)
		}
		short := c
		short.Signature = c.Signature[:SignatureBytes-1]
		if _, err := EncodeCertificate(short); err != ErrSignatureLength {
			t.Fatalf("short signature: %v", err)
		}
		unknown := c
		unknown.Version = 2
		if _, err := EncodeCertificate(unknown); err != ErrVersion {
			t.Fatalf("unknown version: %v", err)
		}
	}
	if !found {
		t.Fatal("no certificate vector")
	}
}
