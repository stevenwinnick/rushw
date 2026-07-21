package app_test

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"rushw/src/internal/app"
	"rushw/src/internal/cards"
	"rushw/src/internal/domain"
	"rushw/src/internal/jsonio"
	"rushw/src/internal/store"
)

// repoRoot walks up from the test's working directory to the module root.
func repoRoot(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("go.mod not found")
		}
		dir = parent
	}
}

func newService(t *testing.T) *app.Service {
	t.Helper()
	db, err := store.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	return app.New(db)
}

func loadExample(t *testing.T, name string) *domain.Entry {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(repoRoot(t), "testdata", "examples", name))
	if err != nil {
		t.Fatal(err)
	}
	entries, err := jsonio.Decode(data)
	if err != nil {
		t.Fatalf("decode %s: %v", name, err)
	}
	if len(entries) != 1 {
		t.Fatalf("expected one entry in %s, got %d", name, len(entries))
	}
	return entries[0]
}

func guidSet(cs []cards.Card) map[string]bool {
	set := map[string]bool{}
	for _, c := range cs {
		set[c.GUID] = true
	}
	return set
}

func frontSet(cs []cards.Card) map[string]bool {
	set := map[string]bool{}
	for _, c := range cs {
		set[c.Front] = true
	}
	return set
}

// The idiomatic example word for each type, its expected lexeme count and card
// count, and representative card fronts. Adding a new type is a one-row change.
var typeCases = []struct {
	name        string
	file        string
	entryType   domain.EntryType
	wantLexemes int
	wantCards   int
	sampleFront []string
}{
	{"noun", "noun.json", domain.EntryNoun, 1, 13, []string{"dog", "Genitive Singular of dog", "dog Gender?", "dog, diminutive"}},
	{"verb", "verb.json", domain.EntryVerb, 2, 13, []string{"to read", "First Person Singular Present Future of to read", "Imperative Plural of to read"}},
	{"adjective", "adjective.json", domain.EntryAdjective, 1, 10, []string{"beautiful", "Feminine of beautiful", "Short Plural of beautiful"}},
	{"other-word", "other-word.json", domain.EntryWord, 1, 1, []string{"quickly"}},
	{"expression", "expression.json", domain.EntryExpression, 1, 1, []string{"How are you?"}},
	{"pattern", "pattern.json", domain.EntryPattern, 0, 2, []string{`Say "I have a dog" using the у + genitive possession pattern`}},
}

func TestEntryLifecycle(t *testing.T) {
	for _, tc := range typeCases {
		t.Run(tc.name, func(t *testing.T) {
			svc := newService(t)

			e := loadExample(t, tc.file)
			if err := svc.Create(e); err != nil {
				t.Fatalf("create: %v", err)
			}
			if e.ID == "" {
				t.Fatal("create should assign an id")
			}

			got, err := svc.Get(e.ID)
			if err != nil {
				t.Fatalf("get: %v", err)
			}
			if got.Type != tc.entryType {
				t.Errorf("type = %s, want %s", got.Type, tc.entryType)
			}
			if len(got.Lexemes) != tc.wantLexemes {
				t.Errorf("lexemes = %d, want %d", len(got.Lexemes), tc.wantLexemes)
			}

			cs, err := svc.Cards(e.ID)
			if err != nil {
				t.Fatalf("cards: %v", err)
			}
			if len(cs) != tc.wantCards {
				t.Errorf("card count = %d, want %d", len(cs), tc.wantCards)
			}
			fronts := frontSet(cs)
			for _, want := range tc.sampleFront {
				if !fronts[want] {
					t.Errorf("missing expected card front %q", want)
				}
			}

			// Editing an unrelated field must preserve every card identity.
			before := guidSet(cs)
			got.Note = strptr("edited note")
			if err := svc.Update(got); err != nil {
				t.Fatalf("update: %v", err)
			}
			after, err := svc.Cards(e.ID)
			if err != nil {
				t.Fatalf("cards after edit: %v", err)
			}
			if !sameSet(before, guidSet(after)) {
				t.Error("card GUIDs changed after an unrelated edit")
			}

			// Deletion cascades; the entry is gone.
			if err := svc.Delete(e.ID); err != nil {
				t.Fatalf("delete: %v", err)
			}
			if _, err := svc.Get(e.ID); !errors.Is(err, store.ErrNotFound) {
				t.Errorf("expected ErrNotFound after delete, got %v", err)
			}
		})
	}
}

func TestCreateRejectsInvalidEntry(t *testing.T) {
	svc := newService(t)
	e := domain.NewEntry(domain.EntryNoun) // no cue, no lemma
	if err := svc.Create(e); err == nil {
		t.Fatal("expected validation error creating an empty noun")
	}
}

func strptr(s string) *string { return &s }

func sameSet(a, b map[string]bool) bool {
	if len(a) != len(b) {
		return false
	}
	for k := range a {
		if !b[k] {
			return false
		}
	}
	return true
}
