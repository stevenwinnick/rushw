package domain

import (
	"fmt"
	"sort"
	"strings"
)

// Enum value sets, referenced by the field specs and validated in the schema.
var (
	GenderValues         = []string{"masculine", "feminine", "neuter", "common"}
	AnimacyValues        = []string{"animate", "inanimate", "mixed"}
	PartOfSpeechValues   = []string{"adverb", "pronoun", "numeral", "preposition", "conjunction", "particle", "interjection", "other"}
	ExpressionTypeValues = []string{"phrase", "collocation", "idiom", "response", "sentence_frame", "discourse_marker"}
	// RegisterValues is not enumerated by the spec; this is a reasonable set.
	RegisterValues = []string{"formal", "neutral", "informal", "colloquial", "slang", "vulgar", "literary"}
)

// SectionForms groups inflected-form fields under a "Forms" heading in the UI.
const SectionForms = "Forms"

const exampleNote = "Prefer an example sentence over a bare form when it aids recall, and include stress marks."

// Field-spec builders keep the type definitions terse and consistent.

func lemma(key, lexemeRole string, required bool, note string) FieldSpec {
	return FieldSpec{Key: key, Kind: KindText, Role: RoleLemma, Required: required, LexemeRole: lexemeRole, UINote: note}
}

func lemmaCard(key, refKey string) FieldSpec {
	return FieldSpec{Key: key, Kind: KindText, Role: RoleLemmaCard, LemmaRefKey: refKey,
		UINote: "Optional override shown on the base card (e.g. an example sentence)."}
}

func attrText(key string, required bool) FieldSpec {
	return FieldSpec{Key: key, Kind: KindText, Role: RoleAttribute, Required: required}
}

func attrEnum(key string, required, genCard bool, enum []string) FieldSpec {
	return FieldSpec{Key: key, Kind: KindEnum, Role: RoleAttribute, Required: required, Enum: enum, GenCard: genCard}
}

func attrBool(key string, genCard bool) FieldSpec {
	return FieldSpec{Key: key, Kind: KindBool, Role: RoleAttribute, GenCard: genCard}
}

func form(key string) FieldSpec {
	return FieldSpec{Key: key, Kind: KindText, Role: RoleForm, Section: SectionForms, UINote: exampleNote}
}

// forms builds a slice of form fields from keys.
func forms(keys ...string) []FieldSpec {
	out := make([]FieldSpec, len(keys))
	for i, k := range keys {
		out[i] = form(k)
	}
	return out
}

var registry = buildRegistry()

func buildRegistry() map[EntryType]EntryTypeSpec {
	specs := []EntryTypeSpec{
		{
			Type: EntryNoun, UserName: "noun", DetailTable: "noun_details",
			Title: func(e *Entry) string { return lemmaTitle(e, "primary") },
			Fields: concat(
				[]FieldSpec{
					lemma("nominative_singular", "primary", true, exampleNote),
					lemmaCard("nominative_singular_card", "nominative_singular"),
					attrEnum("gender", false, true, GenderValues),
					attrEnum("animacy", false, true, AnimacyValues),
					attrBool("indeclinable", true),
					attrBool("plural_only", true),
				},
				forms(
					"genitive_singular", "dative_singular", "accusative_singular",
					"instrumental_singular", "prepositional_singular", "locative_singular",
					"partitive_singular", "nominative_plural", "genitive_plural",
					"dative_plural", "accusative_plural", "instrumental_plural",
					"prepositional_plural",
				),
			),
		},
		{
			Type: EntryVerb, UserName: "verb", DetailTable: "verb_details",
			Title: verbTitle,
			Fields: concat(
				[]FieldSpec{
					lemma("imperfective", "imperfective", false, exampleNote),
					lemmaCard("imperfective_card", "imperfective"),
					lemma("perfective", "perfective", false, exampleNote),
					lemmaCard("perfective_card", "perfective"),
					attrText("government", false),
				},
				forms(
					"first_person_singular_present_future", "second_person_singular_present_future",
					"third_person_singular_present_future", "first_person_plural_present_future",
					"second_person_plural_present_future", "third_person_plural_present_future",
					"past_masculine", "past_feminine", "past_neuter", "past_plural",
					"imperative_singular", "imperative_plural",
				),
			),
		},
		{
			Type: EntryAdjective, UserName: "adjective", DetailTable: "",
			Title: func(e *Entry) string { return lemmaTitle(e, "primary") },
			Fields: concat(
				[]FieldSpec{
					lemma("masculine", "primary", true, exampleNote),
					lemmaCard("masculine_card", "masculine"),
				},
				forms(
					"feminine", "neuter", "plural", "comparative", "superlative",
					"short_masculine", "short_feminine", "short_neuter", "short_plural",
				),
			),
		},
		{
			Type: EntryWord, UserName: "other-word", DetailTable: "word_details",
			Title: func(e *Entry) string { return lemmaTitle(e, "primary") },
			Fields: []FieldSpec{
				lemma("word", "primary", true, exampleNote),
				attrEnum("part_of_speech", true, false, PartOfSpeechValues),
			},
		},
		{
			Type: EntryExpression, UserName: "expression", DetailTable: "expression_details",
			Title: func(e *Entry) string { return lemmaTitle(e, "primary") },
			Fields: []FieldSpec{
				lemma("expression", "primary", true, exampleNote),
				attrEnum("expression_type", false, false, ExpressionTypeValues),
				attrText("literal_english", false),
				attrEnum("register", false, false, RegisterValues),
			},
		},
		{
			Type: EntryPattern, UserName: "pattern", DetailTable: "pattern_details",
			Title: patternTitle,
			Fields: []FieldSpec{
				{Key: "explanation", Kind: KindTextMultiline, Role: RoleAttribute, Required: true},
			},
		},
	}

	m := make(map[EntryType]EntryTypeSpec, len(specs))
	for _, s := range specs {
		m[s.Type] = s
	}
	return m
}

func concat(groups ...[]FieldSpec) []FieldSpec {
	var out []FieldSpec
	for _, g := range groups {
		out = append(out, g...)
	}
	return out
}

func lemmaTitle(e *Entry, role string) string {
	if l, ok := e.Lexeme(role); ok {
		return l.Lemma
	}
	return ""
}

func verbTitle(e *Entry) string {
	imp := lemmaTitle(e, "imperfective")
	perf := lemmaTitle(e, "perfective")
	switch {
	case imp != "" && perf != "":
		return imp + "/" + perf
	case imp != "":
		return imp
	default:
		return perf
	}
}

func patternTitle(e *Entry) string {
	if v, ok := e.Attrs["explanation"]; ok {
		s := strings.TrimSpace(v.Text)
		if len(s) > 60 {
			return string([]rune(s)[:60]) + "..."
		}
		return s
	}
	return ""
}

// Spec returns the entry type spec, and whether the type is known.
func Spec(t EntryType) (EntryTypeSpec, bool) {
	s, ok := registry[t]
	return s, ok
}

// MustSpec returns the entry type spec or panics for an unknown type.
func MustSpec(t EntryType) EntryTypeSpec {
	s, ok := registry[t]
	if !ok {
		panic(fmt.Sprintf("unknown entry type %q", t))
	}
	return s
}

// SpecByUserName resolves a user-facing type name (e.g. "other-word").
func SpecByUserName(name string) (EntryTypeSpec, bool) {
	for _, s := range registry {
		if s.UserName == name {
			return s, true
		}
	}
	return EntryTypeSpec{}, false
}

// UserNames returns the user-facing type names in a stable order.
func UserNames() []string {
	names := make([]string, 0, len(registry))
	for _, s := range registry {
		names = append(names, s.UserName)
	}
	sort.Strings(names)
	return names
}

// AllSpecs returns every entry type spec ordered by type name.
func AllSpecs() []EntryTypeSpec {
	out := make([]EntryTypeSpec, 0, len(registry))
	for _, s := range registry {
		out = append(out, s)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Type < out[j].Type })
	return out
}
