package towerprune

import (
	"bytes"
	"strings"
	"testing"

	dbm "github.com/cometbft/cometbft-db"
	"github.com/cometbft/cometbft/types"
)

func chainOf(t *testing.T, from, to int64, mode Mode) []*PrunedBlock {
	t.Helper()
	var out []*PrunedBlock
	for h := from; h <= to; h++ {
		out = append(out, mustBuild(t, blockAt(t, h, 2), mode))
	}
	return out
}

func openArchive(t *testing.T, db dbm.DB, mode Mode) *Archive {
	t.Helper()
	a, err := OpenArchive(db, mode)
	if err != nil {
		t.Fatal(err)
	}
	return a
}

func TestArchivePutGetRoundTrip(t *testing.T) {
	db := dbm.NewMemDB()
	a := openArchive(t, db, ModeLeafHashes)
	if a.ArchivedHeight() != 0 || a.Mode() != ModeLeafHashes {
		t.Fatal(a.ArchivedHeight(), a.Mode())
	}
	if _, err := a.Get(5); err == nil {
		t.Fatal("got a block from an empty archive")
	}
	blocks := chainOf(t, 5, 8, ModeLeafHashes)
	for _, p := range blocks {
		if err := a.Put(p); err != nil {
			t.Fatal(err)
		}
	}
	if a.ArchivedHeight() != 8 {
		t.Fatal(a.ArchivedHeight())
	}
	for _, p := range blocks {
		got, err := a.Get(p.Height)
		if err != nil {
			t.Fatal(err)
		}
		if got.Height != p.Height || !bytes.Equal(got.HeaderProto, p.HeaderProto) || !bytes.Equal(got.DataProto, p.DataProto) ||
			!bytes.Equal(got.EvidenceProto, p.EvidenceProto) || len(got.LastCommit) != len(p.LastCommit) {
			t.Fatalf("height %d: %+v", p.Height, got)
		}
		if got.LastCommit[1].LeafHash != p.LastCommit[1].LeafHash {
			t.Fatal("leaf hash lost")
		}
		if err = got.VerifyAgainstHeader(); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := a.Get(4); err == nil {
		t.Fatal("got a height below the base")
	}
	if _, err := a.Get(9); err == nil {
		t.Fatal("got a height above the archive")
	}
	// The layout is fixed.
	for _, key := range []string{"tower:block:00000000000000000005", "tower:archived", "tower:mode"} {
		if ok, err := db.Has([]byte(key)); err != nil || !ok {
			t.Fatalf("%s missing: %v", key, err)
		}
	}
	// A reopened archive picks up where it stopped.
	b := openArchive(t, db, ModeLeafHashes)
	if b.ArchivedHeight() != 8 {
		t.Fatal(b.ArchivedHeight())
	}
	if got, err := b.Get(6); err != nil || got.Height != 6 {
		t.Fatal(got, err)
	}
}

func TestArchivedHeightAdvancesMonotonically(t *testing.T) {
	blocks := chainOf(t, 3, 6, ModeLeafHashes)
	// The first Put sets the base, whatever it is.
	a := openArchive(t, dbm.NewMemDB(), ModeLeafHashes)
	if err := a.Put(blocks[0]); err != nil || a.ArchivedHeight() != 3 {
		t.Fatal(a.ArchivedHeight(), err)
	}
	// Identical re-Put at or below the mark is a no-op.
	if err := a.Put(blocks[0]); err != nil || a.ArchivedHeight() != 3 {
		t.Fatal(a.ArchivedHeight(), err)
	}
	// A gap is refused.
	if err := a.Put(blocks[2]); err == nil {
		t.Fatal("skipped height 4")
	}
	if a.ArchivedHeight() != 3 {
		t.Fatal(a.ArchivedHeight())
	}
	for _, p := range blocks[1:] {
		if err := a.Put(p); err != nil {
			t.Fatal(err)
		}
	}
	for _, p := range blocks {
		if err := a.Put(p); err != nil {
			t.Fatalf("re-put %d: %v", p.Height, err)
		}
	}
	if a.ArchivedHeight() != 6 {
		t.Fatal(a.ArchivedHeight())
	}
	// Different bytes at an archived height are an error, and change nothing.
	other := mustBuild(t, blockAt(t, 4, 3), ModeLeafHashes)
	if err := a.Put(other); err == nil {
		t.Fatal("rewrote an archived height")
	}
	got, err := a.Get(4)
	if err != nil || !bytes.Equal(got.HeaderProto, blocks[1].HeaderProto) {
		t.Fatal("archived block changed")
	}
	// Below the base nothing is stored to compare with.
	below := mustBuild(t, blockAt(t, 2, 2), ModeLeafHashes)
	if err = a.Put(below); err == nil {
		t.Fatal("put below the base")
	}
	if a.ArchivedHeight() != 6 {
		t.Fatal(a.ArchivedHeight())
	}
}

func TestPutRefusesUnverifiableBlocksAndWrongForm(t *testing.T) {
	a := openArchive(t, dbm.NewMemDB(), ModeLeafHashes)
	zero := mustBuild(t, blockAt(t, 2, 2), ModeLeafHashes)
	zero.Height = 0
	if err := a.Put(zero); err == nil {
		t.Fatal("put height 0")
	}
	if err := a.Put(nil); err == nil {
		t.Fatal("put nil")
	}
	tampered := mustBuild(t, blockAt(t, 2, 2), ModeLeafHashes)
	tampered.LastCommit[0].LeafHash[3] ^= 1
	if err := a.Put(tampered); err == nil {
		t.Fatal("put a block that fails its header")
	}
	// A leaf_hashes archive does not take a block without its leaves, and a
	// drop_commits archive does not take them.
	if err := a.Put(mustBuild(t, blockAt(t, 2, 2), ModeDropCommits)); err == nil {
		t.Fatal("leaf_hashes archive took a dropped commit")
	}
	d := openArchive(t, dbm.NewMemDB(), ModeDropCommits)
	if err := d.Put(mustBuild(t, blockAt(t, 2, 2), ModeLeafHashes)); err == nil {
		t.Fatal("drop_commits archive took leaves")
	}
	if err := d.Put(mustBuild(t, blockAt(t, 2, 2), ModeDropCommits)); err != nil {
		t.Fatal(err)
	}
	if a.ArchivedHeight() != 0 {
		t.Fatal(a.ArchivedHeight())
	}
}

func TestArchiveHeightOneAndMixedHistory(t *testing.T) {
	db := dbm.NewMemDB()
	a := openArchive(t, db, ModeLeafHashes)
	if err := a.Put(mustBuild(t, types.MakeBlock(1, txs(1), nil, nil), ModeLeafHashes)); err != nil {
		t.Fatal(err)
	}
	if err := a.Put(mustBuild(t, blockAt(t, 2, 2), ModeLeafHashes)); err != nil {
		t.Fatal(err)
	}
	// Switch to drop_commits: earlier records keep their leaves.
	d := openArchive(t, db, ModeDropCommits)
	if err := d.Put(mustBuild(t, blockAt(t, 3, 2), ModeDropCommits)); err != nil {
		t.Fatal(err)
	}
	got, err := d.Get(2)
	if err != nil || len(got.LastCommit) != 2 {
		t.Fatal(got, err)
	}
	got, err = d.Get(3)
	if err != nil || got.LastCommit != nil {
		t.Fatal(got, err)
	}
	got, err = d.Get(1)
	if err != nil || got.LastCommit == nil || len(got.LastCommit) != 0 {
		t.Fatalf("%#v %v", got, err)
	}
	// Identical re-Put of a leaf-form record is still a no-op after the switch.
	if err = d.Put(mustBuild(t, blockAt(t, 2, 2), ModeLeafHashes)); err == nil {
		// Different signatures were generated: bytes differ.
		t.Fatal("different block accepted")
	}
}

// Review Focus 5.
func TestOpenArchiveModeSwitch(t *testing.T) {
	db := dbm.NewMemDB()
	a := openArchive(t, db, ModeLeafHashes)
	if a.Mode() != ModeLeafHashes {
		t.Fatal(a.Mode())
	}
	if stored, _ := db.Get([]byte("tower:mode")); string(stored) != "leaf_hashes" {
		t.Fatalf("stored %q", stored)
	}
	// Same mode is fine.
	if b := openArchive(t, db, ModeLeafHashes); b.Mode() != ModeLeafHashes {
		t.Fatal(b.Mode())
	}
	// leaf -> drop persists.
	if b := openArchive(t, db, ModeDropCommits); b.Mode() != ModeDropCommits {
		t.Fatal(b.Mode())
	}
	if stored, _ := db.Get([]byte("tower:mode")); string(stored) != "drop_commits" {
		t.Fatalf("stored %q", stored)
	}
	if b := openArchive(t, db, ModeDropCommits); b.Mode() != ModeDropCommits {
		t.Fatal(b.Mode())
	}
	// drop -> leaf is refused, and nothing changes.
	if _, err := OpenArchive(db, ModeLeafHashes); err == nil {
		t.Fatal("drop_commits archive reopened as leaf_hashes")
	}
	if stored, _ := db.Get([]byte("tower:mode")); string(stored) != "drop_commits" {
		t.Fatalf("stored %q", stored)
	}
	// An empty database may start in drop_commits directly.
	if b := openArchive(t, dbm.NewMemDB(), ModeDropCommits); b.Mode() != ModeDropCommits {
		t.Fatal(b.Mode())
	}
}

func TestOpenArchiveRefusesOffAndDamage(t *testing.T) {
	for _, mode := range []Mode{ModeOff, Mode(""), Mode("bogus")} {
		db := dbm.NewMemDB()
		if _, err := OpenArchive(db, mode); err == nil {
			t.Fatalf("opened under %q", mode)
		}
		if ok, _ := db.Has([]byte("tower:mode")); ok {
			t.Fatalf("%q stored", mode)
		}
	}
	if _, err := OpenArchive(nil, ModeLeafHashes); err == nil {
		t.Fatal("opened a nil db")
	}
	db := dbm.NewMemDB()
	_ = db.Set([]byte("tower:mode"), []byte("off"))
	if _, err := OpenArchive(db, ModeLeafHashes); err == nil {
		t.Fatal("opened a stored mode of off")
	}
	db = dbm.NewMemDB()
	_ = db.Set([]byte("tower:archived"), []byte("7"))
	if _, err := OpenArchive(db, ModeLeafHashes); err == nil || !strings.Contains(err.Error(), "mode") {
		t.Fatalf("opened a mark without a mode: %v", err)
	}
	db = dbm.NewMemDB()
	_ = db.Set([]byte("tower:mode"), []byte("leaf_hashes"))
	_ = db.Set([]byte("tower:archived"), []byte("seven"))
	if _, err := OpenArchive(db, ModeLeafHashes); err == nil {
		t.Fatal("opened a damaged mark")
	}
}

// An export reads an archive with the mode it holds and writes nothing:
// not a mode into an empty database, not an upgrade.
func TestOpenArchiveForReadingWritesNothing(t *testing.T) {
	empty := dbm.NewMemDB()
	if _, err := OpenArchiveForReading(empty); err == nil {
		t.Fatal("opened a database with no archive")
	}
	if raw, _ := empty.Get([]byte(modeKey)); raw != nil {
		t.Fatalf("stored mode %q", raw)
	}
	for _, mode := range []Mode{ModeLeafHashes, ModeDropCommits} {
		db := dbm.NewMemDB()
		writer := openArchive(t, db, mode)
		blocks := chainOf(t, 3, 4, mode)
		for _, p := range blocks {
			if err := writer.Put(p); err != nil {
				t.Fatal(err)
			}
		}
		reader, err := OpenArchiveForReading(db)
		if err != nil {
			t.Fatal(err)
		}
		if reader.Mode() != mode || reader.ArchivedHeight() != 4 {
			t.Fatalf("%s: mode %s, archived %d", mode, reader.Mode(), reader.ArchivedHeight())
		}
		if got, err := reader.Get(3); err != nil || !bytes.Equal(got.HeaderProto, blocks[0].HeaderProto) {
			t.Fatalf("%s: %v", mode, err)
		}
		if raw, _ := db.Get([]byte(modeKey)); Mode(raw) != mode {
			t.Fatalf("%s: stored mode became %q", mode, raw)
		}
	}
	bad := dbm.NewMemDB()
	if err := bad.Set([]byte(modeKey), []byte(ModeOff)); err != nil {
		t.Fatal(err)
	}
	if _, err := OpenArchiveForReading(bad); err == nil {
		t.Fatal("opened an archive with mode off")
	}
}
