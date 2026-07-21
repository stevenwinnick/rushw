package cards

import (
	"reflect"
	"testing"

	"rushw/src/internal/domain"
)

func nounWithCues(cueIDs ...string) *domain.Entry {
	e := domain.NewEntry(domain.EntryNoun)
	e.ID = "entry-1"
	for i, id := range cueIDs {
		e.Cues = append(e.Cues, domain.Sense{ID: id, GlossEN: []string{"dog", "puppy"}[i]})
	}
	e.Lexemes = []domain.Lexeme{{ID: "lex-1", Role: "primary", Lemma: "соба́ка"}}
	e.Forms = []domain.Form{{ID: "form-1", Kind: "genitive_singular", Value: "соба́ки"}}
	return e
}

func TestDeterministicOrder(t *testing.T) {
	e := nounWithCues("s1")
	first := Generate(e)
	second := Generate(e)
	if !reflect.DeepEqual(first, second) {
		t.Fatal("Generate is not deterministic across calls")
	}
}

func TestMultipleCuesEachGetOwnCards(t *testing.T) {
	e := nounWithCues("s1", "s2")
	cs := Generate(e)
	// Two cues x (base + one form) = 4 cards.
	if len(cs) != 4 {
		t.Fatalf("card count = %d, want 4", len(cs))
	}
	guids := map[string]bool{}
	for _, c := range cs {
		if guids[c.GUID] {
			t.Errorf("duplicate GUID %s across cues", c.GUID)
		}
		guids[c.GUID] = true
	}
	// The same relative cards exist for each cue.
	wantFronts := map[string]bool{
		"dog": true, "Genitive Singular of dog": true,
		"puppy": true, "Genitive Singular of puppy": true,
	}
	for _, c := range cs {
		delete(wantFronts, c.Front)
	}
	if len(wantFronts) != 0 {
		t.Errorf("missing expected fronts: %v", wantFronts)
	}
}

func TestSourceIDsDeriveFromDatabaseIDs(t *testing.T) {
	e := nounWithCues("s1")
	cs := Generate(e)

	// GUIDs depend only on immutable ids, so regenerating after changing only
	// editable text (the gloss) but keeping ids yields the same base GUID.
	baseGUID := cs[0].GUID
	e.Cues[0].GlossEN = "hound"
	regen := Generate(e)
	if regen[0].GUID != baseGUID {
		t.Error("base card GUID changed when only editable text changed")
	}

	// A different entry id produces different GUIDs.
	e2 := nounWithCues("s1")
	e2.ID = "entry-2"
	if Generate(e2)[0].GUID == baseGUID {
		t.Error("cards from different entries share a GUID")
	}
}

func TestEmptyFieldsProduceNoCards(t *testing.T) {
	e := nounWithCues("s1")
	e.Forms = append(e.Forms, domain.Form{ID: "f2", Kind: "dative_singular", Value: "  "})
	e.Cues = append(e.Cues, domain.Sense{ID: "s2", GlossEN: "   "})
	cs := Generate(e)
	for _, c := range cs {
		if c.Front == "Dative Singular of dog" {
			t.Error("whitespace-only form should not produce a card")
		}
	}
	// The whitespace-only cue contributes nothing.
	if len(cs) != 2 {
		t.Fatalf("card count = %d, want 2", len(cs))
	}
}
