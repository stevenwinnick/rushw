package domain

import "time"

// Sense is one English production cue. Each sense produces its own card set.
type Sense struct {
	ID       string
	GlossEN  string
	Position int
}

// CustomField is a user-defined key/value pair producing custom cards.
type CustomField struct {
	ID       string
	Key      string
	Value    string
	Position int
}

// Lexeme carries a Russian lemma. LemmaCard, when set, overrides the base
// card's answer for this lexeme (e.g. an example sentence).
type Lexeme struct {
	ID        string
	Role      string
	Lemma     string
	LemmaCard *string
	Position  int
}

// Form is one explicit inflected form the user chose to remember.
type Form struct {
	ID       string
	Kind     string
	Value    string
	Position int
}

// AttrValue is a value for a RoleAttribute field. Presence in Entry.Attrs
// means the field is "active" and will be persisted; a bool field that is
// active but false is distinct from an absent (inactive) field.
type AttrValue struct {
	// Text holds the value for KindText/KindTextMultiline/KindEnum fields.
	Text string
	// Bool holds the value for KindBool fields.
	Bool bool
}

// Entry is the in-memory representation of a study item. Child collections
// carry stable database IDs so edits preserve identity (and therefore card
// identity). The zero value of an ID means "assign a new one on save".
type Entry struct {
	ID      string
	Type    EntryType
	Note    *string
	Cues    []Sense
	Custom  []CustomField
	Lexemes []Lexeme
	Forms   []Form
	// Attrs is keyed by field Key; presence indicates an active field.
	Attrs     map[string]AttrValue
	CreatedAt time.Time
	UpdatedAt time.Time
}

// NewEntry returns an empty entry of the given type with initialized maps.
func NewEntry(t EntryType) *Entry {
	return &Entry{Type: t, Attrs: map[string]AttrValue{}}
}

// Spec returns the entry type spec for this entry.
func (e *Entry) Spec() EntryTypeSpec { return MustSpec(e.Type) }

// Title returns the human-readable title of the entry.
func (e *Entry) Title() string { return e.Spec().Title(e) }

// Lexeme returns the lexeme with the given role, if present.
func (e *Entry) Lexeme(role string) (Lexeme, bool) {
	for _, l := range e.Lexemes {
		if l.Role == role {
			return l, true
		}
	}
	return Lexeme{}, false
}

// LemmaDisplay returns the value shown on a lexeme's base card: the LemmaCard
// override when set, otherwise the bare lemma.
func (l Lexeme) LemmaDisplay() string {
	if l.LemmaCard != nil && *l.LemmaCard != "" {
		return *l.LemmaCard
	}
	return l.Lemma
}
