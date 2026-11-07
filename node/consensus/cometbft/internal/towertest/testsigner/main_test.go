//go:build !production

package main

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"dytallix.local/consensus/cometbft/internal/tower"
	"dytallix.local/consensus/cometbft/internal/towertest"
)

// fakeNode answers the JSON-RPC methods the certifier calls, as a node
// behind the loopback adapter would, and records each broadcast.
type fakeNode struct {
	height      int64
	lastEpoch   *uint64
	epochLength uint64
	keyID       string
	network     string
	hashes      map[string]string
	broadcasts  [][]byte
}

func (f *fakeNode) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Method string          `json:"method"`
		Params json.RawMessage `json:"params"`
	}
	body, _ := io.ReadAll(r.Body)
	if err := json.Unmarshal(body, &req); err != nil || r.Method != http.MethodPost {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	var result any
	switch req.Method {
	case "status":
		result = map[string]any{"node_info": map[string]any{"network": f.network},
			"sync_info": map[string]any{"latest_block_height": strconv.FormatInt(f.height, 10)}}
	case "abci_query":
		var p struct{ Path string }
		_ = json.Unmarshal(req.Params, &p)
		value, _ := json.Marshal(map[string]any{"certified_height": 0, "last_certified_epoch": f.lastEpoch,
			"frozen": false, "key_id_hex": f.keyID, "epoch_length": f.epochLength})
		if p.Path != "/tower/status" {
			value = []byte("null")
		}
		result = map[string]any{"response": map[string]any{"code": 0, "value": base64.StdEncoding.EncodeToString(value)}}
	case "block":
		var p struct{ Height string }
		_ = json.Unmarshal(req.Params, &p)
		result = map[string]any{"block_id": map[string]any{"hash": f.hashes[p.Height]},
			"block": map[string]any{"header": map[string]any{"height": p.Height}}}
	case "broadcast_tx_sync":
		var p struct{ Tx string }
		_ = json.Unmarshal(req.Params, &p)
		tx, _ := base64.StdEncoding.DecodeString(p.Tx)
		f.broadcasts = append(f.broadcasts, tx)
		result = map[string]any{"code": 0, "log": "", "hash": "AB"}
	default:
		http.Error(w, "method", http.StatusNotFound)
		return
	}
	_ = json.NewEncoder(w).Encode(map[string]any{"jsonrpc": "2.0", "id": 1, "result": result})
}

func newCertifier(t *testing.T, url string) (*certifier, *towertest.Key) {
	t.Helper()
	seed := bytes.Repeat([]byte{0x7e}, towertest.SeedBytes)
	key, err := towertest.KeyFromSeed(seed)
	if err != nil {
		t.Fatal(err)
	}
	return &certifier{rpc: newClient(url), chainID: "tower-e2e", epochLength: 10, key: key}, key
}

// The certifier signs the newest checkpoint at least two blocks below the
// head with the seeded key and submits it in the outer transport JSON; the
// certificate decodes and verifies under the chain's message.
func TestStepSubmitsTheNewestEligibleCheckpoint(t *testing.T) {
	hash := strings.Repeat("C3", 32)
	node := &fakeNode{height: 33, epochLength: 10, network: "tower-e2e", hashes: map[string]string{"30": hash}}
	server := httptest.NewServer(node)
	defer server.Close()
	c, key := newCertifier(t, server.URL)
	id := key.KeyID()
	node.keyID = hex.EncodeToString(id[:])
	epoch, err := c.step(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if epoch != 3 || len(node.broadcasts) != 1 {
		t.Fatalf("epoch %d, %d broadcasts", epoch, len(node.broadcasts))
	}
	var outer struct {
		Type     string `json:"type"`
		Envelope string `json:"envelope_base64"`
	}
	if err := json.Unmarshal(node.broadcasts[0], &outer); err != nil || outer.Type != "checkpoint_certificate" {
		t.Fatalf("transport %s", node.broadcasts[0])
	}
	encoded, err := base64.StdEncoding.DecodeString(outer.Envelope)
	if err != nil || base64.StdEncoding.EncodeToString(encoded) != outer.Envelope {
		t.Fatal("envelope is not canonical base64")
	}
	cert, err := tower.DecodeCertificate(encoded)
	if err != nil {
		t.Fatal(err)
	}
	want, _ := hex.DecodeString(hash)
	if cert.Epoch != 3 || cert.Height != 30 || !bytes.Equal(cert.BlockHash[:], want) || cert.Digest != towertest.Digest {
		t.Fatalf("certificate %+v", cert)
	}
	msg, _ := tower.CertificateMessage("tower-e2e", cert)
	if err := tower.Verify(key.Public(), msg, cert.Signature); err != nil {
		t.Fatal(err)
	}
	// Nothing new: the same epoch is pending, then certified.
	if epoch, err = c.step(context.Background()); err != nil || epoch != 0 || len(node.broadcasts) != 1 {
		t.Fatalf("resubmitted a pending epoch: %d %v", epoch, err)
	}
	three := uint64(3)
	node.lastEpoch = &three
	node.height = 39
	if epoch, err = c.step(context.Background()); err != nil || epoch != 0 || len(node.broadcasts) != 1 {
		t.Fatalf("certified a stale epoch: %d %v", epoch, err)
	}
}

// Below two blocks past the first checkpoint there is nothing to certify;
// epoch 0 (height 0) has no checkpoint.
func TestStepWaitsForTheFirstCheckpoint(t *testing.T) {
	node := &fakeNode{height: 11, epochLength: 10, network: "tower-e2e"}
	server := httptest.NewServer(node)
	defer server.Close()
	c, key := newCertifier(t, server.URL)
	id := key.KeyID()
	node.keyID = hex.EncodeToString(id[:])
	if epoch, err := c.step(context.Background()); err != nil || epoch != 0 || len(node.broadcasts) != 0 {
		t.Fatalf("submitted before the first checkpoint: %d %v", epoch, err)
	}
}

// A chain with another committee key, epoch length or chain ID is refused,
// not signed for.
func TestStepRefusesAnotherChain(t *testing.T) {
	for name, mutate := range map[string]func(*fakeNode){
		"key":     func(f *fakeNode) { f.keyID = strings.Repeat("00", 32) },
		"epoch":   func(f *fakeNode) { f.epochLength = 5 },
		"network": func(f *fakeNode) { f.network = "other" },
	} {
		t.Run(name, func(t *testing.T) {
			node := &fakeNode{height: 33, epochLength: 10, network: "tower-e2e", hashes: map[string]string{"30": strings.Repeat("C3", 32)}}
			server := httptest.NewServer(node)
			defer server.Close()
			c, key := newCertifier(t, server.URL)
			id := key.KeyID()
			node.keyID = hex.EncodeToString(id[:])
			mutate(node)
			if _, err := c.step(context.Background()); err == nil || len(node.broadcasts) != 0 {
				t.Fatalf("signed for another chain: %v", err)
			}
		})
	}
}

func TestLoopbackURL(t *testing.T) {
	for _, ok := range []string{"http://127.0.0.1:26657", "http://[::1]:1"} {
		if err := loopbackURL(ok); err != nil {
			t.Fatalf("%s: %v", ok, err)
		}
	}
	for _, bad := range []string{"https://127.0.0.1:1", "http://localhost:1", "http://10.0.0.1:1", "http://127.0.0.1", "http://127.0.0.1:1/x"} {
		if loopbackURL(bad) == nil {
			t.Fatalf("%s accepted", bad)
		}
	}
}
