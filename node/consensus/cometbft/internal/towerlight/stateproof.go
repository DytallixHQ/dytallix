package towerlight

// A Go port of protocol-types' state_proof module (node/crates/protocol-types/
// src/state_proof.rs), which the node's /state/proof/{key} responses follow.
// A committed value's Jellyfish Merkle proof leads to the state root; the
// root with the head's anchor gives the application hash, which a verified
// header at the next height commits. The tree is jmt 0.12.0 over SHA3-256.
//
// The serialized forms are serde_json's: 32-byte hashes are arrays of 32
// numbers, proof nodes are externally tagged ("Null", {"Internal":{..}},
// {"Leaf":{..}}), and the application hash is SHA-256 over a domain and the
// compact JSON of the root and anchor. testdata/state_proof_vector.json,
// written by the Rust module, keeps the two aligned.

import (
	"bytes"
	"crypto/sha256"
	"crypto/sha3"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strconv"
	"unicode/utf8"

	"dytallix.local/consensus/cometbft/internal/tower"
)

// KeyRecordKey is the chain state key of the committee key record.
const KeyRecordKey = "consensus:tower:v1:key"

const (
	proofTree        = "jmt-0.12.0/sha3-256"
	proofViewVersion = 1
	leafDomain       = "JMT::LeafNode"
	internalDomain   = "JMT::IntrnalNode" // sic: jmt's domain
	appDomain        = "dytallix-cometbft-app-v1"
	genesisDomain    = "dytallix-cometbft-genesis-v1"
	maxSiblings      = 256
	maxRecordBytes   = 1 << 16
	keyRecordSchema  = 1
)

// placeholder is the hash of an empty subtree.
var placeholder = Hash32([]byte("SPARSE_MERKLE_PLACEHOLDER_HASH__"))

// Hash32 is a 32-byte hash, as serde writes [u8; 32]: an array of numbers.
type Hash32 [32]byte

// UnmarshalJSON reads exactly 32 numbers, each a byte.
func (h *Hash32) UnmarshalJSON(raw []byte) error {
	var nums []uint16
	if err := json.Unmarshal(raw, &nums); err != nil {
		return fmt.Errorf("hash: %w", err)
	}
	if len(nums) != len(h) {
		return fmt.Errorf("hash has %d bytes, want %d", len(nums), len(h))
	}
	for i, n := range nums {
		if n > 0xff {
			return fmt.Errorf("hash byte %d is %d", i, n)
		}
		h[i] = byte(n)
	}
	return nil
}

// Anchor is the committed block anchor; with the state root it forms the
// application hash.
type Anchor struct {
	Version          uint32 `json:"version"`
	Height           uint64 `json:"height"`
	EngineHash       string `json:"engine_hash"`
	ParentEngineHash string `json:"parent_engine_hash"`
	TimeSeconds      int64  `json:"time_seconds"`
	TimeNanos        int32  `json:"time_nanos"`
	InputDigest      string `json:"input_digest"`
	ResultDigest     string `json:"result_digest"`
	PriorAppHash     string `json:"prior_app_hash"`
}

// LeafNode is a JMT leaf.
type LeafNode struct {
	KeyHash   Hash32 `json:"key_hash"`
	ValueHash Hash32 `json:"value_hash"`
}

// Hash is the leaf's node hash.
func (n LeafNode) Hash() Hash32 {
	return domainHash(leafDomain, n.KeyHash, n.ValueHash)
}

// InternalNode is a JMT internal node.
type InternalNode struct {
	LeftChild  Hash32 `json:"left_child"`
	RightChild Hash32 `json:"right_child"`
}

// Hash is the internal node's hash.
func (n InternalNode) Hash() Hash32 {
	return domainHash(internalDomain, n.LeftChild, n.RightChild)
}

func domainHash(domain string, a, b Hash32) Hash32 {
	h := sha3.New256()
	h.Write([]byte(domain))
	h.Write(a[:])
	h.Write(b[:])
	return Hash32(h.Sum(nil))
}

// ProofNode is a sibling on the path, typed so a prover cannot forge it: an
// empty subtree (both nil), an internal node or a leaf.
type ProofNode struct {
	Internal *InternalNode
	Leaf     *LeafNode
}

// Hash is the sibling's hash.
func (n ProofNode) Hash() Hash32 {
	switch {
	case n.Internal != nil:
		return n.Internal.Hash()
	case n.Leaf != nil:
		return n.Leaf.Hash()
	}
	return placeholder
}

// UnmarshalJSON reads "Null", {"Internal":{..}} or {"Leaf":{..}}.
func (n *ProofNode) UnmarshalJSON(raw []byte) error {
	var tag string
	if json.Unmarshal(raw, &tag) == nil {
		if tag != "Null" {
			return fmt.Errorf("unknown proof node %q", tag)
		}
		*n = ProofNode{}
		return nil
	}
	var tagged map[string]json.RawMessage
	if err := json.Unmarshal(raw, &tagged); err != nil {
		return fmt.Errorf("proof node: %w", err)
	}
	if len(tagged) != 1 {
		return errors.New("proof node must have exactly one kind")
	}
	for kind, body := range tagged {
		switch kind {
		case "Internal":
			var node InternalNode
			if err := strictUnmarshal(body, &node); err != nil {
				return fmt.Errorf("internal node: %w", err)
			}
			*n = ProofNode{Internal: &node}
		case "Leaf":
			var node LeafNode
			if err := strictUnmarshal(body, &node); err != nil {
				return fmt.Errorf("leaf node: %w", err)
			}
			*n = ProofNode{Leaf: &node}
		default:
			return fmt.Errorf("unknown proof node %q", kind)
		}
	}
	return nil
}

// SparseMerkleProof is jmt's proof; siblings run from the bottom of the path
// to the root.
type SparseMerkleProof struct {
	Leaf     *LeafNode   `json:"leaf"`
	Siblings []ProofNode `json:"siblings"`
}

type sparseMerkleProofJSON struct {
	Leaf          *LeafNode       `json:"leaf"`
	Siblings      []ProofNode     `json:"siblings"`
	PhantomHasher json.RawMessage `json:"phantom_hasher"`
}

// UnmarshalJSON requires phantom_hasher, which serde writes as null.
func (p *SparseMerkleProof) UnmarshalJSON(raw []byte) error {
	var w sparseMerkleProofJSON
	if err := strictUnmarshal(raw, &w); err != nil {
		return err
	}
	if string(w.PhantomHasher) != "null" {
		return errors.New("proof phantom_hasher must be null")
	}
	if w.Siblings == nil {
		return errors.New("proof has no siblings list")
	}
	p.Leaf, p.Siblings = w.Leaf, w.Siblings
	return nil
}

// StateProofView is the node's /state/proof/{key} response. Value is base64;
// hashes are lowercase hex.
type StateProofView struct {
	Version   uint16            `json:"version"`
	Tree      string            `json:"tree"`
	Height    uint64            `json:"height"`
	Key       string            `json:"key"`
	Value     *string           `json:"value"`
	Leaf      *string           `json:"leaf"`
	StateRoot string            `json:"state_root"`
	Anchor    *Anchor           `json:"anchor"`
	AppHash   string            `json:"app_hash"`
	Proof     SparseMerkleProof `json:"proof"`
}

// strictUnmarshal decodes one JSON value with no unknown fields and nothing
// after it.
func strictUnmarshal(raw []byte, v any) error {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		return err
	}
	if _, err := dec.Token(); err != io.EOF {
		return errors.New("trailing data after JSON value")
	}
	return nil
}

// ParseStateProofView decodes a /state/proof response strictly.
func ParseStateProofView(raw []byte) (*StateProofView, error) {
	var v StateProofView
	if err := strictUnmarshal(raw, &v); err != nil {
		return nil, fmt.Errorf("state proof view: %w", err)
	}
	return &v, nil
}

// KeyHash is a key's path: SHA3-256 of the key.
func KeyHash(key []byte) Hash32 { return sha3.Sum256(key) }

// ValueHash is what a leaf commits to: SHA3-256 of SHA3-256 of the value.
func ValueHash(value []byte) Hash32 {
	inner := sha3.Sum256(value)
	return sha3.Sum256(inner[:])
}

func sha3Sum(b []byte) []byte {
	h := sha3.Sum256(b)
	return h[:]
}

func bit(h Hash32, i int) bool { return (h[i/8]>>(7-i%8))&1 == 1 }

func commonPrefixBits(a, b Hash32) int {
	for i := range 256 {
		if bit(a, i) != bit(b, i) {
			return i
		}
	}
	return 256
}

// verify checks that key has value (or, with nil, is absent) under root.
func (p *SparseMerkleProof) verify(root Hash32, key, value []byte) error {
	k := KeyHash(key)
	if len(p.Siblings) > maxSiblings {
		return errors.New("state proof has more than 256 siblings")
	}
	switch {
	case value != nil && p.Leaf != nil:
		if p.Leaf.KeyHash != k || p.Leaf.ValueHash != ValueHash(value) {
			return errors.New("state proof leaf differs from the key and value")
		}
	case value != nil:
		return errors.New("expected an inclusion proof")
	case p.Leaf != nil:
		// Another key's leaf: the only key in the subtree this key would enter.
		if p.Leaf.KeyHash == k || commonPrefixBits(k, p.Leaf.KeyHash) < len(p.Siblings) {
			return errors.New("state proof does not show the key absent")
		}
	}
	hash := placeholder
	if p.Leaf != nil {
		hash = p.Leaf.Hash()
	}
	depth := len(p.Siblings)
	for level, sibling := range p.Siblings {
		if bit(k, depth-1-level) {
			hash = domainHash(internalDomain, sibling.Hash(), hash)
		} else {
			hash = domainHash(internalDomain, hash, sibling.Hash())
		}
	}
	if hash != root {
		return errors.New("state proof does not lead to the state root")
	}
	return nil
}

// writeSerdeString writes s as serde_json does: '"' and '\\' escaped, control
// characters as \b \t \n \f \r or \u00xx (lowercase), everything else as is.
func writeSerdeString(buf *bytes.Buffer, s string) error {
	if !utf8.ValidString(s) {
		return errors.New("string is not UTF-8")
	}
	buf.WriteByte('"')
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case c == '"':
			buf.WriteString(`\"`)
		case c == '\\':
			buf.WriteString(`\\`)
		case c == '\b':
			buf.WriteString(`\b`)
		case c == '\t':
			buf.WriteString(`\t`)
		case c == '\n':
			buf.WriteString(`\n`)
		case c == '\f':
			buf.WriteString(`\f`)
		case c == '\r':
			buf.WriteString(`\r`)
		case c < 0x20:
			const digits = "0123456789abcdef"
			buf.WriteString(`\u00`)
			buf.WriteByte(digits[c>>4])
			buf.WriteByte(digits[c&0xf])
		default:
			buf.WriteByte(c)
		}
	}
	buf.WriteByte('"')
	return nil
}

// field writes ,"name": (the comma unless first) before a value.
func field(buf *bytes.Buffer, first bool, name string) {
	if !first {
		buf.WriteByte(',')
	}
	buf.WriteByte('"')
	buf.WriteString(name)
	buf.WriteString(`":`)
}

// write writes the anchor as serde_json does: fields in declared order.
func (a *Anchor) write(buf *bytes.Buffer) error {
	buf.WriteString(`{"version":`)
	buf.WriteString(strconv.FormatUint(uint64(a.Version), 10))
	buf.WriteString(`,"height":`)
	buf.WriteString(strconv.FormatUint(a.Height, 10))
	for _, f := range []struct {
		name  string
		value string
	}{{"engine_hash", a.EngineHash}, {"parent_engine_hash", a.ParentEngineHash}} {
		field(buf, false, f.name)
		if err := writeSerdeString(buf, f.value); err != nil {
			return err
		}
	}
	buf.WriteString(`,"time_seconds":`)
	buf.WriteString(strconv.FormatInt(a.TimeSeconds, 10))
	buf.WriteString(`,"time_nanos":`)
	buf.WriteString(strconv.FormatInt(int64(a.TimeNanos), 10))
	for _, f := range []struct {
		name  string
		value string
	}{{"input_digest", a.InputDigest}, {"result_digest", a.ResultDigest}, {"prior_app_hash", a.PriorAppHash}} {
		field(buf, false, f.name)
		if err := writeSerdeString(buf, f.value); err != nil {
			return err
		}
	}
	buf.WriteByte('}')
	return nil
}

// AppHash is the application hash of root at height: at genesis from the
// root alone, afterwards from the root and that height's anchor.
func AppHash(height uint64, root Hash32, anchor *Anchor) (Hash32, error) {
	var buf bytes.Buffer
	rootHex := hex.EncodeToString(root[:])
	if anchor == nil {
		if height != 0 {
			return Hash32{}, errors.New("only the genesis state has no anchor")
		}
		buf.WriteString(genesisDomain)
		_ = writeSerdeString(&buf, rootHex)
		return sha256.Sum256(buf.Bytes()), nil
	}
	if height == 0 || anchor.Height != height {
		return Hash32{}, errors.New("anchor height differs from the state height")
	}
	buf.WriteString(appDomain)
	buf.WriteByte('[')
	_ = writeSerdeString(&buf, rootHex)
	buf.WriteByte(',')
	if err := anchor.write(&buf); err != nil {
		return Hash32{}, err
	}
	buf.WriteByte(']')
	return sha256.Sum256(buf.Bytes()), nil
}

func hex32(s string) (Hash32, error) {
	var h Hash32
	if len(s) != 64 {
		return h, errors.New("expected a lowercase 32-byte hexadecimal hash")
	}
	for i := 0; i < len(s); i++ {
		if c := s[i]; (c < '0' || c > '9') && (c < 'a' || c > 'f') {
			return h, errors.New("expected a lowercase 32-byte hexadecimal hash")
		}
	}
	_, err := hex.Decode(h[:], []byte(s))
	return h, err
}

// Verify checks value (decoded from v.Value; nil for an absence proof) for
// v.Key against trusted, the application hash of v.Height from a source the
// caller trusts. The node's own reported hash must agree.
func (v *StateProofView) Verify(value []byte, trusted Hash32) error {
	if v.Version != proofViewVersion || v.Tree != proofTree {
		return errors.New("unsupported state proof view")
	}
	key, err := hex.DecodeString(v.Key)
	if err != nil || len(key) == 0 || hex.EncodeToString(key) != v.Key {
		return errors.New("state proof key is not canonical hexadecimal")
	}
	if (v.Value != nil) != (value != nil) {
		return errors.New("state proof value and leaf differ")
	}
	if value != nil {
		if v.Leaf == nil || *v.Leaf != hex.EncodeToString(sha3Sum(value)) {
			return errors.New("state proof value and leaf differ")
		}
	} else if v.Leaf != nil {
		return errors.New("state proof value and leaf differ")
	}
	root, err := hex32(v.StateRoot)
	if err != nil {
		return fmt.Errorf("state root: %w", err)
	}
	if err = v.Proof.verify(root, key, value); err != nil {
		return err
	}
	computed, err := AppHash(v.Height, root, v.Anchor)
	if err != nil {
		return err
	}
	reported, err := hex32(v.AppHash)
	if err != nil {
		return fmt.Errorf("application hash: %w", err)
	}
	if computed != reported {
		return errors.New("state proof's application hash differs from its root and anchor")
	}
	if computed != trusted {
		return errors.New("state proof does not match the trusted application hash")
	}
	return nil
}

// ProvenValue decodes v.Value and verifies it is v.Key's value against
// trusted; it refuses an absence proof.
func (v *StateProofView) ProvenValue(trusted Hash32) ([]byte, error) {
	if v.Value == nil {
		return nil, errors.New("state proof shows the key absent")
	}
	value, err := base64.StdEncoding.Strict().DecodeString(*v.Value)
	if err != nil {
		return nil, fmt.Errorf("state proof value: %w", err)
	}
	if err = v.Verify(value, trusted); err != nil {
		return nil, err
	}
	return value, nil
}

func writeHash(buf *bytes.Buffer, h Hash32) {
	buf.WriteByte('[')
	for i, b := range h {
		if i > 0 {
			buf.WriteByte(',')
		}
		buf.WriteString(strconv.Itoa(int(b)))
	}
	buf.WriteByte(']')
}

func writeLeaf(buf *bytes.Buffer, n *LeafNode) {
	buf.WriteString(`{"key_hash":`)
	writeHash(buf, n.KeyHash)
	buf.WriteString(`,"value_hash":`)
	writeHash(buf, n.ValueHash)
	buf.WriteByte('}')
}

func writeOptionalString(buf *bytes.Buffer, s *string) error {
	if s == nil {
		buf.WriteString("null")
		return nil
	}
	return writeSerdeString(buf, *s)
}

// Marshal writes the view as serde_json::to_vec writes StateProofView.
func (v *StateProofView) Marshal() ([]byte, error) {
	var buf bytes.Buffer
	buf.WriteByte('{')
	field(&buf, true, "version")
	buf.WriteString(strconv.FormatUint(uint64(v.Version), 10))
	field(&buf, false, "tree")
	if err := writeSerdeString(&buf, v.Tree); err != nil {
		return nil, err
	}
	field(&buf, false, "height")
	buf.WriteString(strconv.FormatUint(v.Height, 10))
	field(&buf, false, "key")
	if err := writeSerdeString(&buf, v.Key); err != nil {
		return nil, err
	}
	field(&buf, false, "value")
	if err := writeOptionalString(&buf, v.Value); err != nil {
		return nil, err
	}
	field(&buf, false, "leaf")
	if err := writeOptionalString(&buf, v.Leaf); err != nil {
		return nil, err
	}
	field(&buf, false, "state_root")
	if err := writeSerdeString(&buf, v.StateRoot); err != nil {
		return nil, err
	}
	field(&buf, false, "anchor")
	if v.Anchor == nil {
		buf.WriteString("null")
	} else if err := v.Anchor.write(&buf); err != nil {
		return nil, err
	}
	field(&buf, false, "app_hash")
	if err := writeSerdeString(&buf, v.AppHash); err != nil {
		return nil, err
	}
	field(&buf, false, "proof")
	buf.WriteString(`{"leaf":`)
	if v.Proof.Leaf == nil {
		buf.WriteString("null")
	} else {
		writeLeaf(&buf, v.Proof.Leaf)
	}
	buf.WriteString(`,"siblings":[`)
	for i, s := range v.Proof.Siblings {
		if i > 0 {
			buf.WriteByte(',')
		}
		switch {
		case s.Internal != nil:
			buf.WriteString(`{"Internal":{"left_child":`)
			writeHash(&buf, s.Internal.LeftChild)
			buf.WriteString(`,"right_child":`)
			writeHash(&buf, s.Internal.RightChild)
			buf.WriteString(`}}`)
		case s.Leaf != nil:
			buf.WriteString(`{"Leaf":`)
			writeLeaf(&buf, s.Leaf)
			buf.WriteByte('}')
		default:
			buf.WriteString(`"Null"`)
		}
	}
	buf.WriteString(`],"phantom_hasher":null}}`)
	return buf.Bytes(), nil
}

// CommitteeKeyRecord is the chain's committee key record
// (node/dytallix-fast-launch/node/src/tower_state.rs): the key in force from
// CurrentEffectiveEpoch, and one waiting to take effect. FloorEpoch is the
// first epoch no key from before the last re-anchor certifies.
type CommitteeKeyRecord struct {
	Schema                uint8
	Current               []byte
	CurrentEffectiveEpoch uint64
	FloorEpoch            uint64
	Pending               *PendingKey
}

// PendingKey is the next key and the first epoch it certifies.
type PendingKey struct {
	Key            []byte
	EffectiveEpoch uint64
}

type pendingJSON struct {
	Key            string `json:"key"`
	EffectiveEpoch uint64 `json:"effective_epoch"`
}

type keyRecordJSON struct {
	Schema                uint8        `json:"schema"`
	Current               string       `json:"current"`
	CurrentEffectiveEpoch uint64       `json:"current_effective_epoch"`
	FloorEpoch            *uint64      `json:"floor_epoch"`
	Pending               *pendingJSON `json:"pending"`
}

func (r *CommitteeKeyRecord) validate() error {
	if r.Schema != keyRecordSchema {
		return errors.New("tower key record schema")
	}
	if len(r.Current) != tower.PublicKeyBytes || (r.Pending != nil && len(r.Pending.Key) != tower.PublicKeyBytes) {
		return errors.New("tower key record holds a key of the wrong size")
	}
	if r.FloorEpoch > r.CurrentEffectiveEpoch {
		return errors.New("tower key record floor is after its current key's first epoch")
	}
	return nil
}

// Encode writes the record's canonical JSON, as the chain stores it.
func (r *CommitteeKeyRecord) Encode() ([]byte, error) {
	if err := r.validate(); err != nil {
		return nil, err
	}
	floor := r.FloorEpoch
	w := keyRecordJSON{Schema: r.Schema, Current: hex.EncodeToString(r.Current), CurrentEffectiveEpoch: r.CurrentEffectiveEpoch, FloorEpoch: &floor}
	if r.Pending != nil {
		w.Pending = &pendingJSON{Key: hex.EncodeToString(r.Pending.Key), EffectiveEpoch: r.Pending.EffectiveEpoch}
	}
	return json.Marshal(w)
}

// DecodeCommitteeKeyRecord decodes a stored record: bounded, canonical (it
// re-encodes to the same bytes) and valid, as the chain decodes it.
func DecodeCommitteeKeyRecord(raw []byte) (*CommitteeKeyRecord, error) {
	if len(raw) > maxRecordBytes {
		return nil, errors.New("tower key record exceeds its bound")
	}
	var w keyRecordJSON
	if err := strictUnmarshal(raw, &w); err != nil {
		return nil, fmt.Errorf("tower key record: %w", err)
	}
	if w.FloorEpoch == nil {
		return nil, errors.New("tower key record has no floor epoch")
	}
	r := &CommitteeKeyRecord{Schema: w.Schema, CurrentEffectiveEpoch: w.CurrentEffectiveEpoch, FloorEpoch: *w.FloorEpoch}
	var err error
	if r.Current, err = hex.DecodeString(w.Current); err != nil {
		return nil, fmt.Errorf("tower key record: %w", err)
	}
	if w.Pending != nil {
		key, err := hex.DecodeString(w.Pending.Key)
		if err != nil {
			return nil, fmt.Errorf("tower key record: %w", err)
		}
		r.Pending = &PendingKey{Key: key, EffectiveEpoch: w.Pending.EffectiveEpoch}
	}
	again, err := r.Encode()
	if err != nil {
		return nil, err
	}
	if !bytes.Equal(again, raw) {
		return nil, errors.New("tower key record is not canonical")
	}
	return r, nil
}
