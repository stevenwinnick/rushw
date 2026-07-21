package jsonio

import (
	"strings"
	"testing"

	"rushw/src/internal/domain"
)

const nounJSON = `{
  "type": "noun",
  "production_cues": ["dog"],
  "nominative_singular": "соба́ка",
  "nominative_singular_card": "У меня́ есть соба́ка.",
  "gender": "feminine",
  "indeclinable": false,
  "genitive_singular": "соба́ки",
  "custom_fields": [{"key": "diminutive", "value": "соба́чка"}]
}`

func TestDecodeNoun(t *testing.T) {
	entries, err := Decode([]byte(nounJSON))
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	e := entries[0]
	if e.Type != domain.EntryNoun {
		t.Errorf("type = %s", e.Type)
	}
	l, ok := e.Lexeme("primary")
	if !ok || l.Lemma != "соба́ка" {
		t.Errorf("lemma = %+v", l)
	}
	if l.LemmaCard == nil || *l.LemmaCard != "У меня́ есть соба́ка." {
		t.Errorf("lemma card = %v", l.LemmaCard)
	}
	if v := e.Attrs["gender"]; v.Text != "feminine" {
		t.Errorf("gender = %q", v.Text)
	}
	if v, ok := e.Attrs["indeclinable"]; !ok || v.Bool {
		t.Errorf("indeclinable = %+v", v)
	}
	if len(e.Custom) != 1 || e.Custom[0].Key != "diminutive" {
		t.Errorf("custom = %+v", e.Custom)
	}
}

func TestEncodeDecodeRoundTrip(t *testing.T) {
	entries, _ := Decode([]byte(nounJSON))
	encoded, err := Encode(entries[0])
	if err != nil {
		t.Fatalf("encode: %v", err)
	}
	again, err := Decode(encoded)
	if err != nil {
		t.Fatalf("re-decode: %v", err)
	}
	a, b := entries[0], again[0]
	if la, _ := a.Lexeme("primary"); func() bool { lb, _ := b.Lexeme("primary"); return la.Lemma != lb.Lemma }() {
		t.Error("lemma changed across round trip")
	}
	if a.Attrs["gender"].Text != b.Attrs["gender"].Text {
		t.Error("gender changed across round trip")
	}
	if len(a.Custom) != len(b.Custom) {
		t.Error("custom fields changed across round trip")
	}
}

func TestDecodeRejectsUnknownField(t *testing.T) {
	_, err := Decode([]byte(`{"type":"noun","production_cues":["x"],"nominative_singular":"y","bogus":"z"}`))
	if err == nil || !strings.Contains(err.Error(), "bogus") {
		t.Fatalf("expected unknown-field error, got %v", err)
	}
}

func TestDecodeArray(t *testing.T) {
	entries, err := Decode([]byte(`[{"type":"other-word","production_cues":["a"],"word":"а","part_of_speech":"particle"},
	{"type":"other-word","production_cues":["b"],"word":"б","part_of_speech":"particle"}]`))
	if err != nil {
		t.Fatalf("decode array: %v", err)
	}
	if len(entries) != 2 {
		t.Fatalf("got %d entries", len(entries))
	}
}
