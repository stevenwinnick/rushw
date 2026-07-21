// Package jsonio converts between the user-facing JSON entry shape and the
// structured domain model. The JSON is flat for scalar fields (lemmas, forms,
// attributes) and uses arrays for production cues and custom fields, which may
// carry ids so edits retain stable identifiers.
package jsonio

import (
	"bytes"
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"rushw/src/internal/domain"
)

// reservedKeys are top-level keys not backed by a field spec.
var reservedKeys = map[string]bool{
	"id": true, "type": true, "production_cues": true,
	"note": true, "custom_fields": true,
}

// Decode parses one entry or an array of entries.
func Decode(data []byte) ([]*domain.Entry, error) {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) > 0 && trimmed[0] == '[' {
		var raws []json.RawMessage
		if err := json.Unmarshal(trimmed, &raws); err != nil {
			return nil, err
		}
		entries := make([]*domain.Entry, 0, len(raws))
		for i, raw := range raws {
			e, err := decodeOne(raw)
			if err != nil {
				return nil, fmt.Errorf("entry %d: %w", i, err)
			}
			entries = append(entries, e)
		}
		return entries, nil
	}
	e, err := decodeOne(trimmed)
	if err != nil {
		return nil, err
	}
	return []*domain.Entry{e}, nil
}

func decodeOne(raw json.RawMessage) (*domain.Entry, error) {
	var obj map[string]json.RawMessage
	if err := json.Unmarshal(raw, &obj); err != nil {
		return nil, err
	}

	typeName, err := stringField(obj, "type")
	if err != nil {
		return nil, err
	}
	if typeName == "" {
		return nil, fmt.Errorf("missing %q", "type")
	}
	spec, ok := domain.SpecByUserName(typeName)
	if !ok {
		if s, ok2 := domain.Spec(domain.EntryType(typeName)); ok2 {
			spec = s
		} else {
			return nil, fmt.Errorf("unknown entry type %q", typeName)
		}
	}

	e := domain.NewEntry(spec.Type)
	if id, err := stringField(obj, "id"); err != nil {
		return nil, err
	} else {
		e.ID = id
	}
	if note, ok := obj["note"]; ok {
		var s string
		if err := json.Unmarshal(note, &s); err != nil {
			return nil, fmt.Errorf("note: %w", err)
		}
		e.Note = &s
	}
	if err := decodeCues(obj, e); err != nil {
		return nil, err
	}
	if err := decodeCustom(obj, e); err != nil {
		return nil, err
	}
	if err := decodeFields(obj, spec, e); err != nil {
		return nil, err
	}
	if err := rejectUnknown(obj, spec); err != nil {
		return nil, err
	}
	return e, nil
}

func decodeCues(obj map[string]json.RawMessage, e *domain.Entry) error {
	raw, ok := obj["production_cues"]
	if !ok {
		return nil
	}
	var items []json.RawMessage
	if err := json.Unmarshal(raw, &items); err != nil {
		return fmt.Errorf("production_cues: %w", err)
	}
	for i, it := range items {
		var s string
		if err := json.Unmarshal(it, &s); err == nil {
			e.Cues = append(e.Cues, domain.Sense{GlossEN: s})
			continue
		}
		var o struct {
			ID      string `json:"id"`
			GlossEN string `json:"gloss_en"`
		}
		if err := json.Unmarshal(it, &o); err != nil {
			return fmt.Errorf("production_cues[%d]: %w", i, err)
		}
		e.Cues = append(e.Cues, domain.Sense{ID: o.ID, GlossEN: o.GlossEN})
	}
	return nil
}

func decodeCustom(obj map[string]json.RawMessage, e *domain.Entry) error {
	raw, ok := obj["custom_fields"]
	if !ok {
		return nil
	}
	// Array of objects is canonical; an object map is accepted for convenience.
	var items []struct {
		ID    string `json:"id"`
		Key   string `json:"key"`
		Value string `json:"value"`
	}
	if err := json.Unmarshal(raw, &items); err == nil {
		for _, it := range items {
			e.Custom = append(e.Custom, domain.CustomField{ID: it.ID, Key: it.Key, Value: it.Value})
		}
		return nil
	}
	var m map[string]string
	if err := json.Unmarshal(raw, &m); err != nil {
		return fmt.Errorf("custom_fields: %w", err)
	}
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		e.Custom = append(e.Custom, domain.CustomField{Key: k, Value: m[k]})
	}
	return nil
}

func decodeFields(obj map[string]json.RawMessage, spec domain.EntryTypeSpec, e *domain.Entry) error {
	// First pass: lemmas, forms, attributes.
	for _, f := range spec.Fields {
		raw, ok := obj[f.Key]
		if !ok {
			continue
		}
		switch f.Role {
		case domain.RoleLemma:
			s, err := asString(raw, f.Key)
			if err != nil {
				return err
			}
			e.Lexemes = append(e.Lexemes, domain.Lexeme{Role: f.LexemeRole, Lemma: s})
		case domain.RoleForm:
			s, err := asString(raw, f.Key)
			if err != nil {
				return err
			}
			e.Forms = append(e.Forms, domain.Form{Kind: f.Key, Value: s})
		case domain.RoleAttribute:
			if err := decodeAttribute(raw, f, e); err != nil {
				return err
			}
		}
	}
	// Second pass: lemma-card overrides now that lexemes exist.
	for _, f := range spec.Fields {
		if f.Role != domain.RoleLemmaCard {
			continue
		}
		raw, ok := obj[f.Key]
		if !ok {
			continue
		}
		s, err := asString(raw, f.Key)
		if err != nil {
			return err
		}
		ref, _ := spec.Field(f.LemmaRefKey)
		if !setLemmaCard(e, ref.LexemeRole, s) {
			return fmt.Errorf("%s: %s must be present to set a card override", f.Key, f.LemmaRefKey)
		}
	}
	return nil
}

func decodeAttribute(raw json.RawMessage, f domain.FieldSpec, e *domain.Entry) error {
	if f.Kind == domain.KindBool {
		var b bool
		if err := json.Unmarshal(raw, &b); err != nil {
			return fmt.Errorf("%s: expected a boolean", f.Key)
		}
		e.Attrs[f.Key] = domain.AttrValue{Bool: b}
		return nil
	}
	s, err := asString(raw, f.Key)
	if err != nil {
		return err
	}
	e.Attrs[f.Key] = domain.AttrValue{Text: s}
	return nil
}

func setLemmaCard(e *domain.Entry, role, card string) bool {
	for i := range e.Lexemes {
		if e.Lexemes[i].Role == role {
			c := card
			e.Lexemes[i].LemmaCard = &c
			return true
		}
	}
	return false
}

func rejectUnknown(obj map[string]json.RawMessage, spec domain.EntryTypeSpec) error {
	var unknown []string
	for k := range obj {
		if reservedKeys[k] {
			continue
		}
		if _, ok := spec.Field(k); !ok {
			unknown = append(unknown, k)
		}
	}
	if len(unknown) == 0 {
		return nil
	}
	sort.Strings(unknown)
	return fmt.Errorf("unknown field(s) for %s: %s", spec.UserName, strings.Join(unknown, ", "))
}

func stringField(obj map[string]json.RawMessage, key string) (string, error) {
	raw, ok := obj[key]
	if !ok {
		return "", nil
	}
	var s string
	if err := json.Unmarshal(raw, &s); err != nil {
		return "", fmt.Errorf("%s: expected a string", key)
	}
	return s, nil
}

func asString(raw json.RawMessage, key string) (string, error) {
	var s string
	if err := json.Unmarshal(raw, &s); err != nil {
		return "", fmt.Errorf("%s: expected a string", key)
	}
	return s, nil
}
