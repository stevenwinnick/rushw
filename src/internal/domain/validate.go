package domain

import (
	"fmt"
	"sort"
	"strings"
)

// FieldError is a single validation problem tied to a field key so the
// interactive form can highlight it.
type FieldError struct {
	Field   string
	Message string
}

// ValidationError aggregates field errors from validating an entry.
type ValidationError struct {
	Errors []FieldError
}

func (v *ValidationError) Error() string {
	parts := make([]string, len(v.Errors))
	for i, e := range v.Errors {
		parts[i] = fmt.Sprintf("%s: %s", Humanize(e.Field), e.Message)
	}
	return strings.Join(parts, "; ")
}

// Validate returns nil if the entry is valid, otherwise a *ValidationError.
func Validate(e *Entry) error {
	spec, ok := Spec(e.Type)
	if !ok {
		return &ValidationError{Errors: []FieldError{{Field: "entry_type", Message: fmt.Sprintf("unknown entry type %q", e.Type)}}}
	}

	var errs []FieldError
	add := func(field, msg string) { errs = append(errs, FieldError{Field: field, Message: msg}) }

	if countNonEmptyCues(e) == 0 {
		add("production_cues", "at least one production cue is required")
	}

	for _, f := range spec.Fields {
		switch f.Role {
		case RoleLemma:
			l, present := e.Lexeme(f.LexemeRole)
			has := present && strings.TrimSpace(l.Lemma) != ""
			if f.Required && !has {
				add(f.Key, "is required")
			}
		case RoleAttribute:
			validateAttribute(e, f, add)
		}
	}

	// A card override without its lemma has nothing to attach to.
	for _, f := range spec.Fields {
		if f.Role != RoleLemmaCard {
			continue
		}
		if l, ok := e.Lexeme(refLexemeRole(spec, f.LemmaRefKey)); !ok || strings.TrimSpace(l.Lemma) == "" {
			if hasLemmaCard(e, spec, f) {
				add(f.Key, fmt.Sprintf("requires %s to be set", Humanize(f.LemmaRefKey)))
			}
		}
	}

	if e.Type == EntryVerb {
		_, imp := e.Lexeme("imperfective")
		_, perf := e.Lexeme("perfective")
		if !imp && !perf {
			add("imperfective", "a verb entry needs at least an imperfective or perfective lexeme")
		}
	}

	for i, cf := range e.Custom {
		if strings.TrimSpace(cf.Key) == "" {
			add(fmt.Sprintf("custom_fields[%d]", i), "custom field key cannot be empty")
		}
	}

	if len(errs) == 0 {
		return nil
	}
	sortFieldErrors(errs)
	return &ValidationError{Errors: errs}
}

func validateAttribute(e *Entry, f FieldSpec, add func(string, string)) {
	v, active := e.Attrs[f.Key]
	if f.Kind == KindEnum {
		if f.Required && (!active || strings.TrimSpace(v.Text) == "") {
			add(f.Key, "is required")
			return
		}
		if active && v.Text != "" && !contains(f.Enum, v.Text) {
			add(f.Key, fmt.Sprintf("must be one of: %s", strings.Join(f.Enum, ", ")))
		}
		return
	}
	if f.Kind == KindText || f.Kind == KindTextMultiline {
		if f.Required && (!active || strings.TrimSpace(v.Text) == "") {
			add(f.Key, "is required")
		}
	}
}

func countNonEmptyCues(e *Entry) int {
	n := 0
	for _, c := range e.Cues {
		if strings.TrimSpace(c.GlossEN) != "" {
			n++
		}
	}
	return n
}

func refLexemeRole(spec EntryTypeSpec, lemmaKey string) string {
	if f, ok := spec.Field(lemmaKey); ok {
		return f.LexemeRole
	}
	return ""
}

func hasLemmaCard(e *Entry, spec EntryTypeSpec, cardField FieldSpec) bool {
	role := refLexemeRole(spec, cardField.LemmaRefKey)
	if l, ok := e.Lexeme(role); ok {
		return l.LemmaCard != nil && strings.TrimSpace(*l.LemmaCard) != ""
	}
	return false
}

func contains(xs []string, v string) bool {
	for _, x := range xs {
		if x == v {
			return true
		}
	}
	return false
}

func sortFieldErrors(errs []FieldError) {
	sort.SliceStable(errs, func(i, j int) bool { return errs[i].Field < errs[j].Field })
}
