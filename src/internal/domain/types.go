// Package domain defines rushw's entry types, their fields, the in-memory
// entry model, and validation. A single field-spec definition per entry type
// is the source of truth that drives the interactive form, JSON parsing,
// persistence, and card generation.
package domain

// EntryType is the stored discriminator for an entry. Note that the
// user-facing "other-word" workflow is stored as EntryWord.
type EntryType string

const (
	EntryNoun       EntryType = "noun"
	EntryVerb       EntryType = "verb"
	EntryAdjective  EntryType = "adjective"
	EntryWord       EntryType = "word"
	EntryExpression EntryType = "expression"
	EntryPattern    EntryType = "pattern"
)

// FieldKind determines how a field is edited and validated.
type FieldKind int

const (
	KindText FieldKind = iota
	KindTextMultiline
	KindEnum
	KindBool
)

// FieldRole determines how a field's value is persisted and carded.
type FieldRole int

const (
	// RoleLemma stores a Russian lemma in the lexemes table.
	RoleLemma FieldRole = iota
	// RoleLemmaCard is an optional display override for a paired lemma's base card.
	RoleLemmaCard
	// RoleForm stores an explicit inflected form in the forms table.
	RoleForm
	// RoleAttribute stores a scalar in the entry type's detail table.
	RoleAttribute
)

// FieldSpec declares one editable field of an entry type. Labels are derived
// from Key so human-readable text stays consistent everywhere (see Humanize).
type FieldSpec struct {
	Key      string
	Kind     FieldKind
	Role     FieldRole
	Required bool

	// Enum holds allowed values for KindEnum fields.
	Enum []string

	// LexemeRole is the lexemes.role stored for a RoleLemma field.
	LexemeRole string
	// LemmaRefKey is the key of the RoleLemma field a RoleLemmaCard overrides.
	LemmaRefKey string

	// Section groups the field in the interactive form ("" is the main section).
	Section string
	// GenCard marks a RoleAttribute that produces a "<cue> <Label>?" card.
	GenCard bool
	// UINote is guidance shown beside the field in the interactive form.
	UINote string
}

// Label is the human-readable field label used in the UI and on cards.
func (f FieldSpec) Label() string { return Humanize(f.Key) }

// EntryTypeSpec is the full definition of one entry type.
type EntryTypeSpec struct {
	Type EntryType
	// UserName is the CLI/user-facing name (e.g. "other-word" for EntryWord).
	UserName string
	// DetailTable is the 1:1 attribute table, or "" if the type has none.
	DetailTable string
	Fields      []FieldSpec
	// Title derives the human title of an entry of this type.
	Title func(*Entry) string
}

// LemmaFields returns the RoleLemma fields in declaration order.
func (s EntryTypeSpec) LemmaFields() []FieldSpec {
	return s.fieldsWithRole(RoleLemma)
}

// FormFields returns the RoleForm fields in declaration order.
func (s EntryTypeSpec) FormFields() []FieldSpec {
	return s.fieldsWithRole(RoleForm)
}

// AttributeFields returns the RoleAttribute fields in declaration order.
func (s EntryTypeSpec) AttributeFields() []FieldSpec {
	return s.fieldsWithRole(RoleAttribute)
}

func (s EntryTypeSpec) fieldsWithRole(role FieldRole) []FieldSpec {
	var out []FieldSpec
	for _, f := range s.Fields {
		if f.Role == role {
			out = append(out, f)
		}
	}
	return out
}

// Field returns the spec for a key, and whether it exists.
func (s EntryTypeSpec) Field(key string) (FieldSpec, bool) {
	for _, f := range s.Fields {
		if f.Key == key {
			return f, true
		}
	}
	return FieldSpec{}, false
}
