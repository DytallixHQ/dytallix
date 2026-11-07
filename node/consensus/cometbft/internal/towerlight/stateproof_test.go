package towerlight

import (
	"bytes"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"os"
	"strings"
	"testing"
)

// stateProofVector is written by protocol-types' state_proof module
// (crates/protocol-types/src/tower_tests.rs, writes_state_proof_vector;
// TOWER_WRITE_VECTORS=1 regenerates it): a depth-two proof with a Null and an
// Internal sibling of a committee key record with a floor and a pending key,
// and a genesis application hash.
type stateProofVector struct {
	ViewJSONHex       string `json:"view_json_hex"`
	AppHashHex        string `json:"app_hash_hex"`
	GenesisRootHex    string `json:"genesis_root_hex"`
	GenesisAppHashHex string `json:"genesis_app_hash_hex"`
}

func loadVector(t *testing.T) (stateProofVector, []byte, Hash32) {
	t.Helper()
	raw, err := os.ReadFile("../../../../crates/protocol-types/testdata/state_proof_vector.json")
	if err != nil {
		t.Fatal(err)
	}
	var v stateProofVector
	if err = json.Unmarshal(raw, &v); err != nil {
		t.Fatal(err)
	}
	view, err := hex.DecodeString(v.ViewJSONHex)
	if err != nil {
		t.Fatal(err)
	}
	var app Hash32
	if _, err = hex.Decode(app[:], []byte(v.AppHashHex)); err != nil {
		t.Fatal(err)
	}
	return v, view, app
}

func TestStateProofVectorFromRust(t *testing.T) {
	v, raw, app := loadVector(t)
	view, err := ParseStateProofView(raw)
	if err != nil {
		t.Fatal(err)
	}
	value, err := base64.StdEncoding.DecodeString(*view.Value)
	if err != nil {
		t.Fatal(err)
	}
	if err = view.Verify(value, app); err != nil {
		t.Fatal(err)
	}
	// Go writes the view back byte for byte.
	again, err := view.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(again, raw) {
		t.Fatalf("re-encoded view differs:\n%s\n%s", again, raw)
	}
	record, err := DecodeCommitteeKeyRecord(value)
	if err != nil {
		t.Fatal(err)
	}
	if record.CurrentEffectiveEpoch != 5 || record.FloorEpoch != 4 || record.Pending == nil || record.Pending.EffectiveEpoch != 9 || len(record.Current) != 1952 {
		t.Fatalf("record %+v", record)
	}
	if encoded, err := record.Encode(); err != nil || !bytes.Equal(encoded, value) {
		t.Fatalf("record re-encodes differently: %v", err)
	}

	var root Hash32
	if _, err = hex.Decode(root[:], []byte(v.GenesisRootHex)); err != nil {
		t.Fatal(err)
	}
	genesis, err := AppHash(0, root, nil)
	if err != nil || hex.EncodeToString(genesis[:]) != v.GenesisAppHashHex {
		t.Fatalf("genesis application hash %x (%v), want %s", genesis, err, v.GenesisAppHashHex)
	}
}

func TestStateProofRejectsChanges(t *testing.T) {
	_, raw, app := loadVector(t)
	parse := func() (*StateProofView, []byte) {
		view, err := ParseStateProofView(raw)
		if err != nil {
			t.Fatal(err)
		}
		value, _ := base64.StdEncoding.DecodeString(*view.Value)
		return view, value
	}
	for name, mutate := range map[string]func(v *StateProofView, value []byte) []byte{
		"anchor time": func(v *StateProofView, value []byte) []byte { v.Anchor.TimeNanos++; return value },
		"anchor hex": func(v *StateProofView, value []byte) []byte {
			v.Anchor.EngineHash = strings.ToUpper(v.Anchor.EngineHash)
			return value
		},
		"root":         func(v *StateProofView, value []byte) []byte { v.StateRoot = strings.Repeat("00", 32); return value },
		"value":        func(v *StateProofView, value []byte) []byte { return append(value, ' ') },
		"no anchor":    func(v *StateProofView, value []byte) []byte { v.Anchor = nil; return value },
		"height":       func(v *StateProofView, value []byte) []byte { v.Height++; return value },
		"sibling":      func(v *StateProofView, value []byte) []byte { v.Proof.Siblings = v.Proof.Siblings[1:]; return value },
		"reported app": func(v *StateProofView, value []byte) []byte { v.AppHash = strings.Repeat("11", 32); return value },
		"tree":         func(v *StateProofView, value []byte) []byte { v.Tree = "jmt"; return value },
		"key case":     func(v *StateProofView, value []byte) []byte { v.Key = strings.ToUpper(v.Key); return value },
	} {
		t.Run(name, func(t *testing.T) {
			view, value := parse()
			value = mutate(view, value)
			if err := view.Verify(value, app); err == nil {
				t.Fatal("verified")
			}
		})
	}
	view, value := parse()
	var other Hash32
	if err := view.Verify(value, other); err == nil {
		t.Fatal("verified against another application hash")
	}
	if err := view.Verify(nil, app); err == nil {
		t.Fatal("verified as absent")
	}
}

func TestStateProofParsingIsStrict(t *testing.T) {
	_, raw, _ := loadVector(t)
	text := string(raw)
	for name, bad := range map[string]string{
		"unknown field":   strings.Replace(text, `"version":1,`, `"version":1,"extra":0,`, 1),
		"short hash":      strings.Replace(text, `"key_hash":[`, `"key_hash":[1,`, 1),
		"unknown node":    strings.Replace(text, `"Null"`, `"Nil"`, 1),
		"phantom":         strings.Replace(text, `"phantom_hasher":null`, `"phantom_hasher":1`, 1),
		"two node kinds":  strings.Replace(text, `{"Internal":{`, `{"Leaf":null,"Internal":{`, 1),
		"trailing":        text + "{}",
		"byte over range": strings.Replace(text, `"key_hash":[`, `"key_hash":[256,`, 1),
	} {
		if bad == text {
			t.Fatalf("%s: mutation did not apply", name)
		}
		if _, err := ParseStateProofView([]byte(bad)); err == nil {
			t.Errorf("%s: parsed", name)
		}
	}
}

func TestCommitteeKeyRecordIsCanonical(t *testing.T) {
	key := strings.Repeat("ab", 1952)
	good := `{"schema":1,"current":"` + key + `","current_effective_epoch":4,"floor_epoch":3,"pending":null}`
	record, err := DecodeCommitteeKeyRecord([]byte(good))
	if err != nil {
		t.Fatal(err)
	}
	if record.CurrentEffectiveEpoch != 4 || record.FloorEpoch != 3 || record.Pending != nil {
		t.Fatalf("record %+v", record)
	}
	for name, bad := range map[string]string{
		"spaces":        strings.Replace(good, `:1,`, `: 1,`, 1),
		"upper hex":     strings.Replace(good, key, strings.ToUpper(key), 1),
		"unknown field": strings.Replace(good, `"pending":null`, `"pending":null,"x":1`, 1),
		"schema":        strings.Replace(good, `"schema":1`, `"schema":2`, 1),
		"short key":     strings.Replace(good, key, key[:100], 1),
		"no pending":    strings.Replace(good, `,"pending":null`, ``, 1),
		"field order":   `{"current":"` + key + `","schema":1,"current_effective_epoch":4,"floor_epoch":3,"pending":null}`,
		"no floor":      strings.Replace(good, `"floor_epoch":3,`, ``, 1),
		"floor after":   strings.Replace(good, `"floor_epoch":3`, `"floor_epoch":5`, 1),
		"short pending": strings.Replace(good, `"pending":null`, `"pending":{"key":"abcd","effective_epoch":5}`, 1),
	} {
		if _, err := DecodeCommitteeKeyRecord([]byte(bad)); err == nil {
			t.Errorf("%s: decoded", name)
		}
	}
}
