//go:build !production

// testsigner is the test certifier of the tower end-to-end run
// (scripts/run_tower_e2e.py): a single-key committee that signs a checkpoint
// certificate for each new epoch and submits it. Test infrastructure only; it
// sits under internal/ and is never a release artifact.
//
//	go run ./internal/towertest/testsigner --rpc URL --chain-id ID --seed-hex 32B --epoch-length E
//
// Each round it:
//  1. reads /tower/status (and refuses a chain whose committee key or epoch
//     length differs from its own) and the head height;
//  2. takes the newest epoch e with e*E <= head-2 above the last certified
//     one, and reads the block hash at e*E;
//  3. signs the certificate message with digest 0xAB x 32 (pure ML-DSA-65,
//     empty context);
//  4. submits {"type":"checkpoint_certificate","envelope_base64":...} with
//     broadcast_tx_sync, the method the load tools send through the gateway
//     (tools/mainnet-preparation/load.py), on the node's loopback adapter.
//
// It skips epochs a stop left behind. One JSON line per event goes to stdout.
package main

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"dytallix.local/consensus/cometbft/internal/towertest"
)

// resubmitAfter is how long a submitted epoch may stay uncertified before the
// certifier signs again.
const resubmitAfter = 20 * time.Second

// client is JSON-RPC over HTTP POST to a node's loopback adapter. The adapter
// serves one request per connection.
type client struct {
	url  string
	http *http.Client
}

func newClient(url string) *client {
	transport := &http.Transport{Proxy: nil, DisableKeepAlives: true}
	return &client{url: url, http: &http.Client{Timeout: 10 * time.Second, Transport: transport}}
}

func (c *client) call(ctx context.Context, method string, params, result any) error {
	body, err := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": 1, "method": method, "params": params})
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.url, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return err
	}
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("%s: HTTP %d: %.200s", method, resp.StatusCode, raw)
	}
	var reply struct {
		Result json.RawMessage `json:"result"`
		Error  *struct {
			Message string `json:"message"`
			Data    string `json:"data"`
		} `json:"error"`
	}
	if err := json.Unmarshal(raw, &reply); err != nil {
		return fmt.Errorf("%s: %w", method, err)
	}
	if reply.Error != nil {
		return fmt.Errorf("%s: %s %s", method, reply.Error.Message, reply.Error.Data)
	}
	return json.Unmarshal(reply.Result, result)
}

type towerStatus struct {
	LastCertifiedEpoch *uint64 `json:"last_certified_epoch"`
	EpochLength        uint64  `json:"epoch_length"`
	KeyIDHex           string  `json:"key_id_hex"`
	Frozen             bool    `json:"frozen"`
}

func (c *client) towerStatus(ctx context.Context) (*towerStatus, error) {
	var result struct {
		Response struct {
			Code  uint32 `json:"code"`
			Log   string `json:"log"`
			Value string `json:"value"`
		} `json:"response"`
	}
	params := map[string]any{"path": "/tower/status", "data": "", "height": "0", "prove": false}
	if err := c.call(ctx, "abci_query", params, &result); err != nil {
		return nil, err
	}
	if result.Response.Code != 0 {
		return nil, fmt.Errorf("/tower/status refused: %s", result.Response.Log)
	}
	raw, err := base64.StdEncoding.DecodeString(result.Response.Value)
	if err != nil {
		return nil, err
	}
	var status towerStatus
	if err := json.Unmarshal(raw, &status); err != nil {
		return nil, err
	}
	return &status, nil
}

// head returns the chain ID and the latest block height.
func (c *client) head(ctx context.Context) (string, uint64, error) {
	var result struct {
		NodeInfo struct {
			Network string `json:"network"`
		} `json:"node_info"`
		SyncInfo struct {
			LatestBlockHeight string `json:"latest_block_height"`
		} `json:"sync_info"`
	}
	if err := c.call(ctx, "status", map[string]any{}, &result); err != nil {
		return "", 0, err
	}
	height, err := strconv.ParseUint(result.SyncInfo.LatestBlockHeight, 10, 64)
	return result.NodeInfo.Network, height, err
}

func (c *client) blockHash(ctx context.Context, height uint64) ([32]byte, error) {
	var hash [32]byte
	var result struct {
		BlockID struct {
			Hash string `json:"hash"`
		} `json:"block_id"`
		Block struct {
			Header struct {
				Height string `json:"height"`
			} `json:"header"`
		} `json:"block"`
	}
	if err := c.call(ctx, "block", map[string]any{"height": strconv.FormatUint(height, 10)}, &result); err != nil {
		return hash, err
	}
	raw, err := hex.DecodeString(result.BlockID.Hash)
	if err != nil || len(raw) != len(hash) || result.Block.Header.Height != strconv.FormatUint(height, 10) {
		return hash, fmt.Errorf("block %d: no 32-byte hash for that height", height)
	}
	copy(hash[:], raw)
	return hash, nil
}

type txResult struct {
	Code uint32 `json:"code"`
	Log  string `json:"log"`
	Hash string `json:"hash"`
}

func (c *client) broadcast(ctx context.Context, tx []byte) (*txResult, error) {
	var result txResult
	err := c.call(ctx, "broadcast_tx_sync", map[string]any{"tx": base64.StdEncoding.EncodeToString(tx)}, &result)
	return &result, err
}

type certifier struct {
	rpc         *client
	chainID     string
	epochLength uint64
	key         *towertest.Key
	pending     uint64
	pendingAt   time.Time
}

func emit(event map[string]any) {
	_ = json.NewEncoder(os.Stdout).Encode(event)
}

// step runs one round and returns the epoch it submitted, or 0.
func (c *certifier) step(ctx context.Context) (uint64, error) {
	network, head, err := c.rpc.head(ctx)
	if err != nil {
		return 0, err
	}
	if network != c.chainID {
		return 0, fmt.Errorf("the node is on chain %q, not %q", network, c.chainID)
	}
	status, err := c.rpc.towerStatus(ctx)
	if err != nil {
		return 0, err
	}
	id := c.key.KeyID()
	if status.EpochLength != c.epochLength || status.KeyIDHex != hex.EncodeToString(id[:]) {
		return 0, fmt.Errorf("the chain's tower (epoch length %d, key %s) is not this certifier's", status.EpochLength, status.KeyIDHex)
	}
	if status.Frozen || head < 2 {
		return 0, nil
	}
	epoch := (head - 2) / c.epochLength
	if epoch == 0 || (status.LastCertifiedEpoch != nil && epoch <= *status.LastCertifiedEpoch) {
		return 0, nil
	}
	if epoch == c.pending && time.Since(c.pendingAt) < resubmitAfter {
		return 0, nil
	}
	height := epoch * c.epochLength
	hash, err := c.rpc.blockHash(ctx, height)
	if err != nil {
		return 0, err
	}
	encoded, err := c.key.Certificate(c.chainID, epoch, height, hash, towertest.Digest)
	if err != nil {
		return 0, err
	}
	tx, err := json.Marshal(struct {
		Type     string `json:"type"`
		Envelope string `json:"envelope_base64"`
	}{"checkpoint_certificate", base64.StdEncoding.EncodeToString(encoded)})
	if err != nil {
		return 0, err
	}
	result, err := c.rpc.broadcast(ctx, tx)
	if err != nil {
		return 0, err
	}
	emit(map[string]any{"event": "submitted", "epoch": epoch, "height": height, "head": head,
		"code": result.Code, "log": result.Log, "hash": result.Hash})
	if result.Code != 0 {
		return 0, fmt.Errorf("certificate for epoch %d refused (%d): %s", epoch, result.Code, result.Log)
	}
	c.pending, c.pendingAt = epoch, time.Now()
	return epoch, nil
}

// loopbackURL accepts only a plain http URL with a numeric loopback host and
// an explicit port, as the export tool does.
func loopbackURL(raw string) error {
	u, err := url.Parse(raw)
	if err != nil {
		return err
	}
	if u.Scheme != "http" || u.User != nil || u.RawQuery != "" || u.Fragment != "" || (u.Path != "" && u.Path != "/") {
		return errors.New("--rpc must be a plain loopback HTTP endpoint")
	}
	host, port, err := net.SplitHostPort(u.Host)
	if err != nil || port == "" {
		return errors.New("--rpc must name an explicit port")
	}
	if ip := net.ParseIP(host); ip == nil || !ip.IsLoopback() {
		return errors.New("--rpc must use a numeric loopback address")
	}
	return nil
}

func run() error {
	rpcURL := flag.String("rpc", "", "the node's loopback HTTP adapter, e.g. http://127.0.0.1:26657")
	chainID := flag.String("chain-id", "", "the chain to certify")
	seedHex := flag.String("seed-hex", "", "the 32-byte seed of the committee key, in hex")
	epochLength := flag.Uint64("epoch-length", 0, "the chain's tower epoch length")
	interval := flag.Duration("interval", time.Second, "time between rounds")
	flag.Parse()
	if flag.NArg() != 0 || *chainID == "" || *epochLength < 2 || *interval <= 0 {
		return errors.New("usage: testsigner --rpc URL --chain-id ID --seed-hex 32B --epoch-length E")
	}
	if err := loopbackURL(*rpcURL); err != nil {
		return err
	}
	seed, err := hex.DecodeString(*seedHex)
	if err != nil {
		return errors.New("--seed-hex is not hex")
	}
	key, err := towertest.KeyFromSeed(seed)
	if err != nil {
		return err
	}
	c := &certifier{rpc: newClient(*rpcURL), chainID: *chainID, epochLength: *epochLength, key: key}
	id := key.KeyID()
	emit(map[string]any{"event": "ready", "chain_id": *chainID, "key_id_hex": hex.EncodeToString(id[:])})
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	ticker := time.NewTicker(*interval)
	defer ticker.Stop()
	for {
		if _, err := c.step(ctx); err != nil && ctx.Err() == nil {
			emit(map[string]any{"event": "error", "error": err.Error()})
		}
		select {
		case <-ctx.Done():
			emit(map[string]any{"event": "stopped"})
			return nil
		case <-ticker.C:
		}
	}
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "testsigner:", err)
		os.Exit(1)
	}
}
