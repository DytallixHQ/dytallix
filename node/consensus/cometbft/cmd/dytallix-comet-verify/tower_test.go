package main

import (
	"bytes"
	"crypto/rand"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"dytallix.local/consensus/cometbft/internal/tower"
	"dytallix.local/consensus/cometbft/internal/towerlight"
	circl "github.com/cloudflare/circl/sign/mldsa/mldsa65"
	"github.com/cometbft/cometbft/crypto/tmhash"
	cmtversion "github.com/cometbft/cometbft/proto/tendermint/version"
	"github.com/cometbft/cometbft/types"
	"github.com/cometbft/cometbft/version"
)

const towerChain = "tower-cli-test"

// towerBundle is a bundle of headers 1..4 and the genesis key's certificate
// of block 4, and the key's id.
func towerBundle(t *testing.T) (*towerlight.Bundle, []*types.Header, [32]byte) {
	t.Helper()
	pk, sk, err := circl.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	pub, _ := pk.MarshalBinary()
	var headers []*types.Header
	var entries []towerlight.HeaderEntry
	var prev types.BlockID
	for h := int64(1); h <= 4; h++ {
		header := &types.Header{
			Version: cmtversion.Consensus{Block: version.BlockProtocol}, ChainID: towerChain, Height: h,
			Time: time.Unix(1_790_000_000+h, 0), LastBlockID: prev,
			ValidatorsHash: tmhash.Sum([]byte("vals")), NextValidatorsHash: tmhash.Sum([]byte("vals")),
			AppHash: tmhash.Sum([]byte{byte(h)}), ProposerAddress: make([]byte, 20),
		}
		encoded, err := towerlight.EncodeHeader(header)
		if err != nil {
			t.Fatal(err)
		}
		headers = append(headers, header)
		entries = append(entries, towerlight.HeaderEntry{Height: h, HeaderProtoHex: encoded})
		prev = types.BlockID{Hash: header.Hash(), PartSetHeader: types.PartSetHeader{Total: 1, Hash: tmhash.Sum(nil)}}
	}
	c := tower.Certificate{Version: 1, Epoch: 1, Height: 4, KeyID: tower.KeyID(pub)}
	copy(c.BlockHash[:], headers[3].Hash())
	msg, err := tower.CertificateMessage(towerChain, c)
	if err != nil {
		t.Fatal(err)
	}
	c.Signature = make([]byte, circl.SignatureSize)
	if err = circl.SignTo(sk, msg, nil, false, c.Signature); err != nil {
		t.Fatal(err)
	}
	raw := []byte{1}
	raw = binary.BigEndian.AppendUint64(raw, c.Epoch)
	raw = binary.BigEndian.AppendUint64(raw, c.Height)
	raw = append(append(append(append(raw, c.BlockHash[:]...), c.Digest[:]...), c.KeyID[:]...), c.Signature...)
	return &towerlight.Bundle{
		ChainID: towerChain, TrustKeyHex: hex.EncodeToString(pub),
		Certificates: []string{hex.EncodeToString(raw)}, Headers: entries,
	}, headers, c.KeyID
}

func writeJSON(t *testing.T, v any) string {
	t.Helper()
	raw, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "file.json")
	if err = os.WriteFile(path, raw, 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestTowerVerifyPrintsTheHeaderHash(t *testing.T) {
	bundle, headers, id := towerBundle(t)
	path := writeJSON(t, bundle)
	var out bytes.Buffer
	if err := run([]string{"tower", "--bundle", path, "--height", "2", "--trust-key-id", hex.EncodeToString(id[:]), "--epoch-length", "4",
		"--chain-id", towerChain, "--trust-effective-epoch", "0"}, &out); err != nil {
		t.Fatal(err)
	}
	if got, want := out.String(), hex.EncodeToString(headers[1].Hash())+"\n"; got != want {
		t.Fatalf("printed %q, want %q", got, want)
	}
}

func TestTowerVerifyRejects(t *testing.T) {
	bundle, _, id := towerBundle(t)
	good := writeJSON(t, bundle)
	pin := hex.EncodeToString(id[:])
	other := strings.Repeat("ab", 32)

	broken := *bundle
	broken.Headers = append([]towerlight.HeaderEntry(nil), bundle.Headers...)
	broken.Headers[1] = broken.Headers[0]
	broken.Headers[1].Height = 2

	withReanchor := *bundle
	withReanchor.Reanchors = []towerlight.Reanchor{{Height: 2, LightBlocksProtoHex: []string{"00"}, KeyProofHex: "00"}}
	reanchored := writeJSON(t, withReanchor)

	extra := filepath.Join(t.TempDir(), "extra.json")
	raw, _ := json.Marshal(bundle)
	if err := os.WriteFile(extra, append(raw[:len(raw)-1], []byte(`,"unknown":1}`)...), 0o600); err != nil {
		t.Fatal(err)
	}

	cases := map[string][]string{
		"no pin":            {"tower", "--bundle", good, "--height", "2"},
		"other pin":         {"tower", "--bundle", good, "--height", "2", "--trust-key-id", other},
		"short pin":         {"tower", "--bundle", good, "--height", "2", "--trust-key-id", "abcd"},
		"no bundle":         {"tower", "--height", "2", "--trust-key-id", pin},
		"missing bundle":    {"tower", "--bundle", filepath.Join(t.TempDir(), "none"), "--height", "2", "--trust-key-id", pin},
		"no height":         {"tower", "--bundle", good, "--trust-key-id", pin},
		"above certified":   {"tower", "--bundle", good, "--height", "5", "--trust-key-id", pin},
		"broken chain":      {"tower", "--bundle", writeJSON(t, &broken), "--height", "1", "--trust-key-id", pin},
		"unknown field":     {"tower", "--bundle", extra, "--height", "2", "--trust-key-id", pin},
		"re-anchor alone":   {"tower", "--bundle", reanchored, "--height", "2", "--trust-key-id", pin},
		"missing trusted":   {"tower", "--bundle", reanchored, "--height", "2", "--trust-key-id", pin, "--trusted", filepath.Join(t.TempDir(), "none")},
		"positional":        {"tower", "--bundle", good, "--height", "2", "--trust-key-id", pin, "extra"},
		"bad trusting time": {"tower", "--bundle", good, "--height", "2", "--trust-key-id", pin, "--trusting-period", "0s"},
	}
	for name, args := range cases {
		cases[name] = append(args, "--epoch-length", "4", "--chain-id", towerChain, "--trust-effective-epoch", "0")
	}
	// R25: the epoch length is required and pinned by the caller.
	cases["no epoch length"] = []string{"tower", "--bundle", good, "--height", "2", "--trust-key-id", pin}
	cases["zero epoch length"] = []string{"tower", "--bundle", good, "--height", "2", "--trust-key-id", pin, "--epoch-length", "0"}
	cases["other epoch length"] = []string{"tower", "--bundle", good, "--height", "2", "--trust-key-id", pin, "--epoch-length", "2", "--chain-id", towerChain, "--trust-effective-epoch", "0"}
	// R33 and R30: the chain ID and the genesis key's first epoch are
	// required and pinned by the caller.
	base := []string{"tower", "--bundle", good, "--height", "2", "--trust-key-id", pin, "--epoch-length", "4"}
	cases["no chain id"] = append(append([]string(nil), base...), "--trust-effective-epoch", "0")
	cases["other chain id"] = append(append([]string(nil), base...), "--chain-id", "another-chain", "--trust-effective-epoch", "0")
	cases["no effective epoch"] = append(append([]string(nil), base...), "--chain-id", towerChain)
	cases["later effective epoch"] = append(append([]string(nil), base...), "--chain-id", towerChain, "--trust-effective-epoch", "2")
	for name, args := range cases {
		t.Run(name, func(t *testing.T) {
			var out bytes.Buffer
			if err := run(args, &out); err == nil {
				t.Fatalf("accepted; printed %q", out.String())
			}
			if out.Len() != 0 {
				t.Fatalf("printed %q on failure", out.String())
			}
		})
	}
	// The re-anchor refusal names the missing trusted header.
	if err := run([]string{"tower", "--bundle", reanchored, "--height", "2", "--trust-key-id", pin, "--epoch-length", "4",
		"--chain-id", towerChain, "--trust-effective-epoch", "0"}, &bytes.Buffer{}); err == nil || !strings.Contains(err.Error(), "trusted header") {
		t.Fatalf("re-anchor without --trusted: %v", err)
	}
}
