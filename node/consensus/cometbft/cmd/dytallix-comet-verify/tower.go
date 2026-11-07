package main

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"

	"dytallix.local/consensus/cometbft/internal/tower"
	"dytallix.local/consensus/cometbft/internal/towerlight"
)

// maxTrustedHeaderBytes bounds a trusted header file: a header and a
// validator set of at most a few hundred ML-DSA-65 keys.
const maxTrustedHeaderBytes = 4 << 20

// readBoundedJSON decodes the regular file at path, of at most limit bytes,
// into v, refusing unknown fields and trailing data.
func readBoundedJSON(path string, limit int64, v any) error {
	info, err := os.Stat(path)
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() || info.Size() > limit {
		return fmt.Errorf("%s must be a regular file of at most %d bytes", path, limit)
	}
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	raw, err := io.ReadAll(io.LimitReader(f, limit+1))
	if err != nil {
		return err
	}
	if int64(len(raw)) > limit {
		return fmt.Errorf("%s grew beyond %d bytes", path, limit)
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err = dec.Decode(v); err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	if _, err = dec.Token(); err != io.EOF {
		return fmt.Errorf("%s: trailing data", path)
	}
	return nil
}

// runTower verifies the header at --height from a tower bundle and prints
// its hash. The bundle's genesis committee key must have the pinned
// --trust-key-id and certifies from the pinned --trust-effective-epoch, the
// bundle must be of the pinned --chain-id, and certificates are bound to
// heights by the pinned --epoch-length: a bundle cannot vouch for its own
// trust key, chain or epoch length (Rulings R25, R30, R33).
func runTower(args []string, stdout io.Writer) error {
	flags := flag.NewFlagSet("dytallix-comet-verify tower", flag.ContinueOnError)
	bundlePath := flags.String("bundle", "", "tower bundle from dytallix-light-export --tower")
	height := flags.Int64("height", 0, "height of the header to verify")
	trustKeyID := flags.String("trust-key-id", "", "pinned id (SHA3-256, 64 hex) of the chain's genesis committee key")
	trustedPath := flags.String("trusted", "", "trusted header JSON; required when the bundle has a re-anchor")
	epochLength := flags.Uint64("epoch-length", 0, "pinned tower epoch length of the chain (required); a certificate for epoch e is of block e times this")
	period := flags.Duration("trusting-period", towerlight.DefaultTrustingPeriod, "how long after its time the trusted header stays trusted; below the chain's evidence age")
	chainID := flags.String("chain-id", "", "pinned chain ID (required); a bundle of any other chain is refused")
	trustEpoch := flags.Uint64("trust-effective-epoch", 0, "pinned first epoch of the genesis committee key, the chain's tower initial_effective_epoch (required)")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if flags.NArg() != 0 || *bundlePath == "" || *height < 1 {
		return errors.New("usage: dytallix-comet-verify tower --bundle FILE --height H --chain-id ID --trust-key-id HEX --trust-effective-epoch E --epoch-length N [--trusted FILE] [--trusting-period D]")
	}
	if *epochLength == 0 {
		return errors.New("--epoch-length must be the chain's pinned tower epoch length")
	}
	if *chainID == "" {
		return errors.New("--chain-id must be the pinned chain ID")
	}
	pinnedEpoch := false
	flags.Visit(func(f *flag.Flag) { pinnedEpoch = pinnedEpoch || f.Name == "trust-effective-epoch" })
	if !pinnedEpoch {
		return errors.New("--trust-effective-epoch must be the genesis committee key's pinned first epoch")
	}
	pinned, err := hex.DecodeString(*trustKeyID)
	if err != nil || len(pinned) != 32 {
		return errors.New("--trust-key-id must be the 64-hex id of the genesis committee key")
	}
	if *period <= 0 {
		return errors.New("--trusting-period must be positive")
	}
	var bundle towerlight.Bundle
	if err = readBoundedJSON(*bundlePath, towerlight.MaxBundleBytes, &bundle); err != nil {
		return err
	}
	trustKey, err := hex.DecodeString(bundle.TrustKeyHex)
	if err != nil {
		return errors.New("bundle trust key is not hex")
	}
	if id := tower.KeyID(trustKey); !bytes.Equal(id[:], pinned) {
		return fmt.Errorf("bundle trust key %x is not the pinned genesis committee key", id)
	}
	var trusted *towerlight.TrustedHeader
	if *trustedPath != "" {
		trusted = new(towerlight.TrustedHeader)
		if err = readBoundedJSON(*trustedPath, maxTrustedHeaderBytes, trusted); err != nil {
			return err
		}
	}
	opts := towerlight.DefaultOptions()
	opts.TrustingPeriod = *period
	opts.EpochLength = *epochLength
	opts.ChainID = *chainID
	opts.TrustEffectiveEpoch = trustEpoch
	header, err := towerlight.VerifyHeaderWith(&bundle, trusted, *height, opts)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintln(stdout, hex.EncodeToString(header.Hash()))
	return err
}
