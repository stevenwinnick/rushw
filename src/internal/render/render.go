// Package render produces human-readable text for entries and derived cards,
// shared by the CLI preview commands and the interactive delete confirmation.
package render

import (
	"fmt"
	"strings"

	"rushw/src/internal/cards"
	"rushw/src/internal/domain"
)

// Entry renders an entry as readable text. Only active fields are shown so
// empty optionals never produce blank labels.
func Entry(e *domain.Entry) string {
	spec := e.Spec()
	var b strings.Builder
	fmt.Fprintf(&b, "%s entry: %s\n", domain.Humanize(spec.UserName), e.Title())
	fmt.Fprintf(&b, "ID: %s\n", e.ID)

	if cues := activeCues(e); len(cues) > 0 {
		fmt.Fprintf(&b, "Production Cues: %s\n", strings.Join(cues, ", "))
	}

	for _, f := range spec.Fields {
		switch f.Role {
		case domain.RoleLemma:
			if l, ok := e.Lexeme(f.LexemeRole); ok {
				line := l.Lemma
				if l.LemmaCard != nil {
					line += fmt.Sprintf("  (card: %s)", *l.LemmaCard)
				}
				fmt.Fprintf(&b, "%s: %s\n", f.Label(), line)
			}
		case domain.RoleForm:
			if v, ok := formValue(e, f.Key); ok {
				fmt.Fprintf(&b, "%s: %s\n", f.Label(), v)
			}
		case domain.RoleAttribute:
			if v, ok := e.Attrs[f.Key]; ok {
				if f.Kind == domain.KindBool {
					fmt.Fprintf(&b, "%s: %t\n", f.Label(), v.Bool)
				} else {
					fmt.Fprintf(&b, "%s: %s\n", f.Label(), v.Text)
				}
			}
		}
	}

	for _, c := range e.Custom {
		fmt.Fprintf(&b, "Custom [%s]: %s\n", c.Key, c.Value)
	}
	if e.Note != nil {
		fmt.Fprintf(&b, "Note: %s\n", *e.Note)
	}
	return b.String()
}

// Cards renders derived cards as a numbered list.
func Cards(cs []cards.Card) string {
	if len(cs) == 0 {
		return "(no cards)\n"
	}
	var b strings.Builder
	for i, c := range cs {
		fmt.Fprintf(&b, "%d. [%s]\n", i+1, c.GUID)
		fmt.Fprintf(&b, "   Front: %s\n", c.Front)
		fmt.Fprintf(&b, "   Back:  %s\n", strings.ReplaceAll(c.Back, "\n", "\n          "))
	}
	return b.String()
}

func activeCues(e *domain.Entry) []string {
	var out []string
	for _, c := range e.Cues {
		out = append(out, c.GlossEN)
	}
	return out
}

func formValue(e *domain.Entry, kind string) (string, bool) {
	for _, f := range e.Forms {
		if f.Kind == kind {
			return f.Value, true
		}
	}
	return "", false
}
