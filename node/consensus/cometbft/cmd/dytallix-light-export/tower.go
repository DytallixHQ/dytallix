package main

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"dytallix.local/consensus/cometbft/internal/enginepqc"
	"dytallix.local/consensus/cometbft/internal/lightblocks"
	"dytallix.local/consensus/cometbft/internal/tower"
	"dytallix.local/consensus/cometbft/internal/towerlight"
	"dytallix.local/consensus/cometbft/internal/towerprune"
	dbm "github.com/cometbft/cometbft-db"
	cfg "github.com/cometbft/cometbft/config"
	cmtproto "github.com/cometbft/cometbft/proto/tendermint/types"
	rpchttp "github.com/cometbft/cometbft/rpc/client/http"
	"github.com/cometbft/cometbft/store"
	"github.com/cometbft/cometbft/types"
)

// maxEpochScan bounds the certificate queries of one export.
const maxEpochScan = lightblocks.MaxExport

var errOutputExists = errors.New("the bundle file already exists")

// towerStatus is the part of /tower/status an export reads.
type towerStatus struct {
	CertifiedHeight    uint64  `json:"certified_height"`
	LastCertifiedEpoch *uint64 `json:"last_certified_epoch"`
	EpochLength        uint64  `json:"epoch_length"`
}

// towerChain answers the tower queries (Towers plan 1, Task 6). A missing
// certificate or rotation is nil.
type towerChain interface {
	towerStatus(ctx context.Context) (*towerStatus, error)
	towerCertificate(ctx context.Context, epoch uint64) ([]byte, error)
	towerRotation(ctx context.Context, keyID [32]byte) ([]byte, error)
}

// headerReader returns the header a node holds at a height.
type headerReader interface {
	header(height int64) (*types.Header, error)
}

// blockMetaReader is the part of the block store an export reads.
type blockMetaReader interface {
	LoadBlockMeta(height int64) *types.BlockMeta
}

// storeHeaders reads a header from the block store, or, once pruned, from the
// tower archive.
type storeHeaders struct {
	blocks  blockMetaReader
	archive *towerprune.Archive
}

func (s storeHeaders) header(height int64) (*types.Header, error) {
	if meta := s.blocks.LoadBlockMeta(height); meta != nil {
		return &meta.Header, nil
	}
	if s.archive == nil {
		return nil, fmt.Errorf("block %d is not held and the node has no tower archive", height)
	}
	p, err := s.archive.Get(height)
	if err != nil {
		return nil, fmt.Errorf("block %d is neither held nor archived: %w", height, err)
	}
	var pb cmtproto.Header
	if err = pb.Unmarshal(p.HeaderProto); err != nil {
		return nil, fmt.Errorf("archived header %d: %w", height, err)
	}
	header, err := types.HeaderFromProto(&pb)
	if err != nil {
		return nil, fmt.Errorf("archived header %d: %w", height, err)
	}
	return &header, nil
}

// exportTower collects what verifies every header from through to: the first
// certificate of each epoch from the one at or above from until one at or
// above to, the rotations that bring their keys from the genesis key
// trustKey, and the headers from from up to the last certificate's block. It
// refuses a key that arrived by re-anchor (no rotation introduces it): the
// node proves its key record only at its head, so the export cannot write a
// re-anchor for a past key. The bundle is verified before it is returned.
func exportTower(ctx context.Context, chain towerChain, headers headerReader, chainID string, trustKey []byte, from, to int64) (*towerlight.Bundle, error) {
	if from < 1 || to < from || to-from >= lightblocks.MaxExport {
		return nil, errors.New("export heights out of range")
	}
	if len(trustKey) != tower.PublicKeyBytes {
		return nil, errors.New("the genesis committee key is not an ML-DSA-65 public key")
	}
	status, err := chain.towerStatus(ctx)
	if err != nil {
		return nil, fmt.Errorf("tower status: %w", err)
	}
	if status.EpochLength == 0 {
		return nil, errors.New("tower status has no epoch length")
	}
	if status.LastCertifiedEpoch == nil {
		return nil, errors.New("the chain has certified no epoch yet")
	}
	// The epoch length is written for the operator; a verifier pins its own.
	bundle := &towerlight.Bundle{ChainID: chainID, TrustKeyHex: hex.EncodeToString(trustKey), EpochLength: status.EpochLength}
	first := (uint64(from) + status.EpochLength - 1) / status.EpochLength
	var certified uint64
	var keys [][32]byte
	for epoch, scanned := first, 0; epoch <= *status.LastCertifiedEpoch && certified < uint64(to); epoch++ {
		if scanned++; scanned > maxEpochScan {
			return nil, fmt.Errorf("no certificate at or above %d within %d epochs", to, maxEpochScan)
		}
		raw, err := chain.towerCertificate(ctx, epoch)
		if err != nil {
			return nil, fmt.Errorf("certificate %d: %w", epoch, err)
		}
		if raw == nil {
			continue
		}
		c, err := tower.DecodeCertificate(raw)
		if err != nil || c.Epoch != epoch {
			return nil, fmt.Errorf("certificate %d does not decode as that epoch's", epoch)
		}
		bundle.Certificates = append(bundle.Certificates, hex.EncodeToString(raw))
		keys = append(keys, c.KeyID)
		certified = c.Height
	}
	if certified < uint64(to) {
		return nil, fmt.Errorf("no certificate at or above height %d", to)
	}
	if bundle.Rotations, err = rotationsFor(ctx, chain, tower.KeyID(trustKey), keys); err != nil {
		return nil, err
	}
	if certified-uint64(from) >= towerlight.MaxHeaders {
		return nil, errors.New("the certified block is too far above the first height")
	}
	for h := from; h <= int64(certified); h++ {
		header, err := headers.header(h)
		if err != nil {
			return nil, err
		}
		encoded, err := towerlight.EncodeHeader(header)
		if err != nil {
			return nil, fmt.Errorf("header %d: %w", h, err)
		}
		bundle.Headers = append(bundle.Headers, towerlight.HeaderEntry{Height: h, HeaderProtoHex: encoded})
	}
	// A self-check with the chain's reported epoch length and this chain's
	// ID. It trusts the genesis key from epoch 0, the widest window; a
	// verifier pins the chain's own first epoch.
	opts := towerlight.DefaultOptions()
	opts.EpochLength = status.EpochLength
	opts.ChainID = chainID
	opts.TrustEffectiveEpoch = new(uint64)
	for _, h := range []int64{from, to} {
		if _, err := towerlight.VerifyHeaderWith(bundle, nil, h, opts); err != nil {
			return nil, fmt.Errorf("the exported bundle does not verify header %d: %w", h, err)
		}
	}
	return bundle, nil
}

// rotationsFor returns the rotations that lead from the genesis key to each
// key in keys, each rotation once.
func rotationsFor(ctx context.Context, chain towerChain, genesis [32]byte, keys [][32]byte) ([]string, error) {
	have := map[[32]byte]bool{genesis: true}
	var out []string
	for _, id := range keys {
		for steps := 0; !have[id]; steps++ {
			if steps >= towerlight.MaxRotations {
				return nil, errors.New("rotation chain exceeds its bound")
			}
			raw, err := chain.towerRotation(ctx, id)
			if err != nil {
				return nil, fmt.Errorf("rotation to %x: %w", id, err)
			}
			if raw == nil {
				return nil, fmt.Errorf("no rotation introduces key %x: it arrived by re-anchor, which a tower export does not write", id)
			}
			r, err := tower.DecodeRotation(raw)
			if err != nil || tower.KeyID(r.NewKey) != id {
				return nil, fmt.Errorf("rotation to %x does not decode as that key's", id)
			}
			out = append(out, hex.EncodeToString(raw))
			have[id] = true
			id = r.SignerKeyID
		}
	}
	return out, nil
}

// rpcTower answers the tower queries through a node's ABCI query RPC.
type rpcTower struct{ client *rpchttp.HTTP }

func (q rpcTower) query(ctx context.Context, path string) ([]byte, error) {
	res, err := q.client.ABCIQuery(ctx, path, nil)
	if err != nil {
		return nil, err
	}
	if res.Response.Code != 0 {
		return nil, fmt.Errorf("%s: code %d: %s", path, res.Response.Code, res.Response.Log)
	}
	return res.Response.Value, nil
}

func (q rpcTower) towerStatus(ctx context.Context) (*towerStatus, error) {
	raw, err := q.query(ctx, "/tower/status")
	if err != nil {
		return nil, err
	}
	var status towerStatus
	if err = json.Unmarshal(raw, &status); err != nil {
		return nil, fmt.Errorf("/tower/status: %w", err)
	}
	return &status, nil
}

// encoded reads {"encoded_hex": ...} or null.
func (q rpcTower) encoded(ctx context.Context, path string) ([]byte, error) {
	raw, err := q.query(ctx, path)
	if err != nil {
		return nil, err
	}
	var value *struct {
		EncodedHex string `json:"encoded_hex"`
	}
	if err = json.Unmarshal(raw, &value); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	if value == nil {
		return nil, nil
	}
	return hex.DecodeString(value.EncodedHex)
}

func (q rpcTower) towerCertificate(ctx context.Context, epoch uint64) ([]byte, error) {
	return q.encoded(ctx, "/tower/certificate/"+strconv.FormatUint(epoch, 10))
}

func (q rpcTower) towerRotation(ctx context.Context, id [32]byte) ([]byte, error) {
	return q.encoded(ctx, "/tower/rotation/"+hex.EncodeToString(id[:]))
}

// loopbackURL accepts a plain HTTP endpoint on a numeric loopback address, as
// dytallix-comet-verify does.
func loopbackURL(raw string) error {
	u, err := url.Parse(raw)
	if err != nil {
		return err
	}
	if u.Scheme != "http" || u.User != nil || u.RawQuery != "" || u.Fragment != "" || (u.Path != "" && u.Path != "/") {
		return errors.New("RPC URL must be a plain loopback HTTP endpoint")
	}
	ip := net.ParseIP(u.Hostname())
	if ip == nil || !ip.IsLoopback() || u.Port() == "" {
		return errors.New("RPC URL must use a numeric loopback address and explicit port")
	}
	return nil
}

// writeNew writes data to a file that must not exist.
func writeNew(path string, data []byte) error {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if errors.Is(err, os.ErrExist) {
		return fmt.Errorf("%w: %s", errOutputExists, path)
	}
	if err != nil {
		return err
	}
	if _, err = f.Write(data); err == nil {
		err = f.Sync()
	}
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		os.Remove(path)
	}
	return err
}

// openArchive opens the node's tower archive for reading, or returns nil when
// the node has none. It writes nothing: no database is created and no mode is
// set (the engine keeps it at <db_dir>/tower_archive.db).
func openArchive(config *cfg.Config) (*towerprune.Archive, func(), error) {
	if _, err := os.Stat(filepath.Join(config.DBDir(), "tower_archive.db")); errors.Is(err, os.ErrNotExist) {
		return nil, func() {}, nil
	} else if err != nil {
		return nil, nil, err
	}
	db, err := dbm.NewDB("tower_archive", dbm.BackendType(config.DBBackend), config.DBDir())
	if err != nil {
		return nil, nil, err
	}
	archive, err := towerprune.OpenArchiveForReading(db)
	if err != nil {
		db.Close()
		return nil, nil, err
	}
	return archive, func() { db.Close() }, nil
}

// runTower writes a tower bundle for heights from..to of the node at home,
// whose RPC at rpcURL answers the tower queries.
func runTower(home, rpcURL, out, trustKeyHex string, from, to int64) error {
	if home == "" || out == "" || !filepath.IsAbs(out) || trustKeyHex == "" {
		return errors.New("usage: dytallix-light-export --tower --home HOME --rpc URL --from H1 --to H2 --out ABSOLUTE_FILE --trust-key HEX")
	}
	if err := loopbackURL(rpcURL); err != nil {
		return err
	}
	trustKey, err := hex.DecodeString(trustKeyHex)
	if err != nil || len(trustKey) != tower.PublicKeyBytes {
		return errors.New("--trust-key must be the chain's genesis committee key in hex")
	}
	if _, err = os.Lstat(out); err == nil {
		return fmt.Errorf("%w: %s", errOutputExists, out)
	}
	config, err := enginepqc.ReadConfig(home)
	if err != nil {
		return err
	}
	genesis, err := types.GenesisDocFromFile(config.GenesisFile())
	if err != nil {
		return err
	}
	blockDB, err := cfg.DefaultDBProvider(&cfg.DBContext{ID: "blockstore", Config: config})
	if err != nil {
		return err
	}
	defer blockDB.Close()
	archive, closeArchive, err := openArchive(config)
	if err != nil {
		return err
	}
	defer closeArchive()
	client, err := rpchttp.New(rpcURL, "/websocket")
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()
	headers := storeHeaders{blocks: store.NewBlockStore(blockDB), archive: archive}
	bundle, err := exportTower(ctx, rpcTower{client: client}, headers, genesis.ChainID, trustKey, from, to)
	if err != nil {
		return err
	}
	raw, err := json.Marshal(bundle)
	if err != nil {
		return err
	}
	if err = writeNew(out, raw); err != nil {
		return err
	}
	id := tower.KeyID(trustKey)
	return json.NewEncoder(os.Stdout).Encode(map[string]any{
		"version": exportVersion, "chain_id": genesis.ChainID, "from": from, "to": to,
		"trust_key_id": hex.EncodeToString(id[:]), "certificates": len(bundle.Certificates),
		"rotations": len(bundle.Rotations), "headers": len(bundle.Headers), "epoch_length": bundle.EpochLength,
	})
}
