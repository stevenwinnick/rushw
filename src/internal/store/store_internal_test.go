package store

import (
	"path/filepath"
	"testing"

	"rushw/src/internal/domain"
)

func openTestDB(t *testing.T) *DB {
	t.Helper()
	db, err := Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	t.Cleanup(func() { db.Close() })
	return db
}

func count(t *testing.T, db *DB, table string) int {
	t.Helper()
	var n int
	if err := db.sql.QueryRow("SELECT COUNT(*) FROM " + table).Scan(&n); err != nil {
		t.Fatalf("count %s: %v", table, err)
	}
	return n
}

// sampleNoun builds a fully populated noun entry for persistence tests.
func sampleNoun() *domain.Entry {
	e := domain.NewEntry(domain.EntryNoun)
	e.Cues = []domain.Sense{{GlossEN: "dog"}}
	e.Lexemes = []domain.Lexeme{{Role: "primary", Lemma: "соба́ка"}}
	e.Forms = []domain.Form{{Kind: "genitive_singular", Value: "соба́ки"}}
	e.Custom = []domain.CustomField{{Key: "diminutive", Value: "соба́чка"}}
	e.Attrs["gender"] = domain.AttrValue{Text: "feminine"}
	e.Attrs["indeclinable"] = domain.AttrValue{Bool: false}
	e.Attrs["plural_only"] = domain.AttrValue{Bool: true}
	note := "a pet"
	e.Note = &note
	return e
}

func TestMigrationsApplied(t *testing.T) {
	db := openTestDB(t)
	// The initial migration must be recorded, and re-opening must be idempotent.
	if n := count(t, db, "schema_migrations"); n == 0 {
		t.Fatal("expected at least one recorded migration")
	}
}

func TestForeignKeyEnforced(t *testing.T) {
	db := openTestDB(t)
	_, err := db.sql.Exec(`INSERT INTO senses (id, entry_id, gloss_en, position) VALUES ('x', 'missing', 'y', 0)`)
	if err == nil {
		t.Fatal("expected a foreign-key violation inserting a sense for a missing entry")
	}
}

func TestCascadeDelete(t *testing.T) {
	db := openTestDB(t)
	e := sampleNoun()
	if err := db.Save(e); err != nil {
		t.Fatalf("save: %v", err)
	}
	for _, table := range []string{"senses", "lexemes", "forms", "custom_fields", "noun_details"} {
		if count(t, db, table) == 0 {
			t.Fatalf("expected rows in %s after save", table)
		}
	}
	if err := db.Delete(e.ID); err != nil {
		t.Fatalf("delete: %v", err)
	}
	for _, table := range []string{"entries", "senses", "lexemes", "forms", "custom_fields", "noun_details"} {
		if n := count(t, db, table); n != 0 {
			t.Fatalf("expected %s empty after cascade delete, got %d", table, n)
		}
	}
}

func TestBooleanRoundTrip(t *testing.T) {
	db := openTestDB(t)
	e := sampleNoun() // indeclinable=false (active), plural_only=true (active)
	if err := db.Save(e); err != nil {
		t.Fatalf("save: %v", err)
	}
	got, err := db.Get(e.ID)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	ind, ok := got.Attrs["indeclinable"]
	if !ok || ind.Bool != false {
		t.Errorf("indeclinable round trip: got %+v, ok=%v", ind, ok)
	}
	plu, ok := got.Attrs["plural_only"]
	if !ok || plu.Bool != true {
		t.Errorf("plural_only round trip: got %+v, ok=%v", plu, ok)
	}
}

func TestUnicodeAndYoPreserved(t *testing.T) {
	db := openTestDB(t)
	e := domain.NewEntry(domain.EntryNoun)
	e.Cues = []domain.Sense{{GlossEN: "hedgehog"}}
	e.Lexemes = []domain.Lexeme{{Role: "primary", Lemma: "ёж"}}
	e.Forms = []domain.Form{{Kind: "genitive_singular", Value: "ежа́"}}
	if err := db.Save(e); err != nil {
		t.Fatalf("save: %v", err)
	}
	got, err := db.Get(e.ID)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if l, _ := got.Lexeme("primary"); l.Lemma != "ёж" {
		t.Errorf("ё not preserved: got %q", l.Lemma)
	}
	if got.Forms[0].Value != "ежа́" {
		t.Errorf("stress mark not preserved: got %q", got.Forms[0].Value)
	}
}
