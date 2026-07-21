package domain

import "testing"

func fieldErrors(t *testing.T, e *Entry) map[string]string {
	t.Helper()
	err := Validate(e)
	if err == nil {
		return nil
	}
	ve, ok := err.(*ValidationError)
	if !ok {
		t.Fatalf("expected *ValidationError, got %T", err)
	}
	out := map[string]string{}
	for _, fe := range ve.Errors {
		out[fe.Field] = fe.Message
	}
	return out
}

func TestValidateRequiresProductionCue(t *testing.T) {
	e := NewEntry(EntryNoun)
	e.Lexemes = []Lexeme{{Role: "primary", Lemma: "соба́ка"}}
	if errs := fieldErrors(t, e); errs["production_cues"] == "" {
		t.Fatalf("expected a production_cues error, got %v", errs)
	}
}

func TestValidateRequiresRequiredLemma(t *testing.T) {
	e := NewEntry(EntryNoun)
	e.Cues = []Sense{{GlossEN: "dog"}}
	if errs := fieldErrors(t, e); errs["nominative_singular"] == "" {
		t.Fatalf("expected nominative_singular required error, got %v", errs)
	}
}

func TestValidateRequiredEnum(t *testing.T) {
	e := NewEntry(EntryWord)
	e.Cues = []Sense{{GlossEN: "quickly"}}
	e.Lexemes = []Lexeme{{Role: "primary", Lemma: "бы́стро"}}
	// part_of_speech is a required enum that is missing here.
	if errs := fieldErrors(t, e); errs["part_of_speech"] == "" {
		t.Fatalf("expected part_of_speech required error, got %v", errs)
	}

	e.Attrs["part_of_speech"] = AttrValue{Text: "not-a-pos"}
	if errs := fieldErrors(t, e); errs["part_of_speech"] == "" {
		t.Fatalf("expected part_of_speech membership error, got %v", errs)
	}

	e.Attrs["part_of_speech"] = AttrValue{Text: "adverb"}
	if err := Validate(e); err != nil {
		t.Fatalf("expected valid entry, got %v", err)
	}
}

func TestValidateVerbAspect(t *testing.T) {
	base := func() *Entry {
		e := NewEntry(EntryVerb)
		e.Cues = []Sense{{GlossEN: "to read"}}
		return e
	}

	// Neither aspect present is invalid.
	if errs := fieldErrors(t, base()); errs["imperfective"] == "" {
		t.Fatal("expected an error when a verb has no lexeme")
	}

	// A single unpaired verb is valid.
	imperfectiveOnly := base()
	imperfectiveOnly.Lexemes = []Lexeme{{Role: "imperfective", Lemma: "чита́ть"}}
	if err := Validate(imperfectiveOnly); err != nil {
		t.Fatalf("imperfective-only verb should be valid, got %v", err)
	}

	// A perfective-only verb is valid.
	perfectiveOnly := base()
	perfectiveOnly.Lexemes = []Lexeme{{Role: "perfective", Lemma: "прочита́ть"}}
	if err := Validate(perfectiveOnly); err != nil {
		t.Fatalf("perfective-only verb should be valid, got %v", err)
	}
}

func TestHumanize(t *testing.T) {
	cases := map[string]string{
		"nominative_singular":                  "Nominative Singular",
		"first_person_singular_present_future": "First Person Singular Present Future",
		"word":                                 "Word",
	}
	for in, want := range cases {
		if got := Humanize(in); got != want {
			t.Errorf("Humanize(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestNormalizeForSearch(t *testing.T) {
	// Stress marks and case are folded away.
	if got := NormalizeForSearch("СОБА́КА"); got != "собака" {
		t.Errorf("normalize with stress = %q, want %q", got, "собака")
	}
	if NormalizeForSearch("Ёж") != NormalizeForSearch("ёж") {
		t.Error("normalize should fold case for ё")
	}
}
