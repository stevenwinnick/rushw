package jsonio

import (
	"bytes"
	"encoding/json"

	"rushw/src/internal/domain"
)

// kv is one ordered JSON member.
type kv struct {
	key string
	val any
}

// Encode renders an entry as canonical, indented JSON matching the decode
// shape, with deterministic key order for stable round-trips and diffs.
func Encode(e *domain.Entry) ([]byte, error) {
	spec := e.Spec()
	var members []kv

	if e.ID != "" {
		members = append(members, kv{"id", e.ID})
	}
	members = append(members, kv{"type", spec.UserName})
	members = append(members, kv{"production_cues", encodeCues(e.Cues)})
	if e.Note != nil {
		members = append(members, kv{"note", *e.Note})
	}

	for _, f := range spec.Fields {
		switch f.Role {
		case domain.RoleLemma:
			if l, ok := e.Lexeme(f.LexemeRole); ok {
				members = append(members, kv{f.Key, l.Lemma})
			}
		case domain.RoleLemmaCard:
			ref, _ := spec.Field(f.LemmaRefKey)
			if l, ok := e.Lexeme(ref.LexemeRole); ok && l.LemmaCard != nil {
				members = append(members, kv{f.Key, *l.LemmaCard})
			}
		case domain.RoleForm:
			if v, ok := formValue(e, f.Key); ok {
				members = append(members, kv{f.Key, v})
			}
		case domain.RoleAttribute:
			if v, ok := e.Attrs[f.Key]; ok {
				if f.Kind == domain.KindBool {
					members = append(members, kv{f.Key, v.Bool})
				} else {
					members = append(members, kv{f.Key, v.Text})
				}
			}
		}
	}

	if len(e.Custom) > 0 {
		members = append(members, kv{"custom_fields", encodeCustom(e.Custom)})
	}
	return marshalOrdered(members)
}

func encodeCues(cues []domain.Sense) []any {
	out := make([]any, len(cues))
	for i, c := range cues {
		if c.ID == "" {
			out[i] = c.GlossEN
		} else {
			out[i] = map[string]string{"id": c.ID, "gloss_en": c.GlossEN}
		}
	}
	return out
}

func encodeCustom(custom []domain.CustomField) []any {
	out := make([]any, len(custom))
	for i, c := range custom {
		m := map[string]string{"key": c.Key, "value": c.Value}
		if c.ID != "" {
			m["id"] = c.ID
		}
		out[i] = m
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

// marshalOrdered marshals ordered members into an indented JSON object.
func marshalOrdered(members []kv) ([]byte, error) {
	var buf bytes.Buffer
	buf.WriteString("{\n")
	for i, m := range members {
		keyJSON, err := json.Marshal(m.key)
		if err != nil {
			return nil, err
		}
		valJSON, err := json.MarshalIndent(m.val, "  ", "  ")
		if err != nil {
			return nil, err
		}
		buf.WriteString("  ")
		buf.Write(keyJSON)
		buf.WriteString(": ")
		buf.Write(valJSON)
		if i < len(members)-1 {
			buf.WriteByte(',')
		}
		buf.WriteByte('\n')
	}
	buf.WriteString("}\n")
	return buf.Bytes(), nil
}
