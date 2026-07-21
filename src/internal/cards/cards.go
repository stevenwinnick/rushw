// Package cards derives flashcards from an entry. Generation is deterministic
// and card identity is derived from immutable database ids so that editing an
// entry updates existing Anki notes rather than resetting their scheduling.
package cards

import (
	"crypto/sha256"
	"encoding/base64"
	"strings"

	"rushw/src/internal/domain"
)

// Card is one derived flashcard.
type Card struct {
	// SourceID is a stable identifier built from immutable database ids.
	SourceID string
	// GUID is the Anki note identifier, deterministically derived from SourceID.
	GUID  string
	Front string
	// Back may contain newlines; the exporter converts them for the target.
	Back string
}

// Generate returns the entry's cards in a deterministic order: for each
// production cue, a base card, then one card per explicit form, then attribute
// cards, then custom-field cards.
func Generate(e *domain.Entry) []Card {
	var out []Card
	for _, sense := range e.Cues {
		cue := strings.TrimSpace(sense.GlossEN)
		if cue == "" {
			continue
		}
		out = append(out, baseCard(e, sense, cue))
		out = append(out, formCards(e, sense, cue)...)
		out = append(out, attributeCards(e, sense, cue)...)
		out = append(out, customCards(e, sense, cue)...)
	}
	return out
}

func baseCard(e *domain.Entry, sense domain.Sense, cue string) Card {
	return newCard(sourceID(e.ID, sense.ID, "base", ""), cue, baseBack(e))
}

// baseBack is the answer for the base card plus optional literal gloss and note.
func baseBack(e *domain.Entry) string {
	lines := []string{baseAnswer(e)}
	if e.Type == domain.EntryExpression {
		if v, ok := e.Attrs["literal_english"]; ok && strings.TrimSpace(v.Text) != "" {
			lines = append(lines, "Literally: "+v.Text)
		}
	}
	if e.Note != nil && strings.TrimSpace(*e.Note) != "" {
		lines = append(lines, "Note: "+*e.Note)
	}
	return strings.Join(lines, "\n")
}

// baseAnswer is the Russian answer shown on the base card: the joined lexeme
// displays, or (for lexeme-less types like patterns) the explanation.
func baseAnswer(e *domain.Entry) string {
	if len(e.Lexemes) > 0 {
		parts := make([]string, len(e.Lexemes))
		for i, l := range e.Lexemes {
			parts[i] = l.LemmaDisplay()
		}
		return strings.Join(parts, " / ")
	}
	if v, ok := e.Attrs["explanation"]; ok {
		return v.Text
	}
	return ""
}

func formCards(e *domain.Entry, sense domain.Sense, cue string) []Card {
	var out []Card
	for _, f := range e.Forms {
		if strings.TrimSpace(f.Value) == "" {
			continue
		}
		front := domain.Humanize(f.Kind) + " of " + cue
		out = append(out, newCard(sourceID(e.ID, sense.ID, "form", f.ID), front, f.Value))
	}
	return out
}

func attributeCards(e *domain.Entry, sense domain.Sense, cue string) []Card {
	var out []Card
	for _, f := range e.Spec().AttributeFields() {
		if !f.GenCard {
			continue
		}
		v, active := e.Attrs[f.Key]
		if !active {
			continue
		}
		var back string
		if f.Kind == domain.KindBool {
			back = yesNo(v.Bool)
		} else {
			if strings.TrimSpace(v.Text) == "" {
				continue
			}
			back = v.Text
		}
		front := cue + " " + f.Label() + "?"
		out = append(out, newCard(sourceID(e.ID, sense.ID, "attr", f.Key), front, back))
	}
	return out
}

func customCards(e *domain.Entry, sense domain.Sense, cue string) []Card {
	var out []Card
	for _, cf := range e.Custom {
		if strings.TrimSpace(cf.Value) == "" || strings.TrimSpace(cf.Key) == "" {
			continue
		}
		front := cue + ", " + cf.Key
		out = append(out, newCard(sourceID(e.ID, sense.ID, "custom", cf.ID), front, cf.Value))
	}
	return out
}

func newCard(sourceID, front, back string) Card {
	return Card{SourceID: sourceID, GUID: guid(sourceID), Front: front, Back: back}
}

// sourceID composes a stable identifier from immutable ids and a fixed kind.
func sourceID(entryID, senseID, kind, ref string) string {
	s := entryID + "|s:" + senseID + "|" + kind
	if ref != "" {
		s += ":" + ref
	}
	return s
}

// guid derives a short, stable, URL-safe Anki note id from a source id.
func guid(sourceID string) string {
	sum := sha256.Sum256([]byte(sourceID))
	return base64.RawURLEncoding.EncodeToString(sum[:10])
}

func yesNo(b bool) string {
	if b {
		return "yes"
	}
	return "no"
}
