package tui

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"rushw/src/internal/domain"
)

func nounForm(t *testing.T) *FormModel {
	t.Helper()
	spec, ok := domain.Spec(domain.EntryNoun)
	if !ok {
		t.Fatal("noun spec missing")
	}
	return NewForm(spec, ModeAdd, nil)
}

func typeStr(m *FormModel, s string) {
	for _, r := range s {
		m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
	}
}

func focusKey(m *FormModel, key string) {
	for i, r := range m.rows {
		if r.key == key {
			m.cursor = i
			m.syncFocus()
			return
		}
	}
}

func focusCollection(m *FormModel, collection string, index int) {
	m.cursor = m.findRow(collection, index)
	m.syncFocus()
}

func TestFormBuildsEntry(t *testing.T) {
	m := nounForm(t)

	focusCollection(m, "cue", 0)
	typeStr(m, "dog")

	focusKey(m, "nominative_singular")
	typeStr(m, "соба́ка")

	// Enum: cycle to the third option (none, masculine, feminine).
	focusKey(m, "gender")
	m.Update(tea.KeyMsg{Type: tea.KeyRight})
	m.Update(tea.KeyMsg{Type: tea.KeyRight})

	// Bool: cycle from unset to yes.
	focusKey(m, "indeclinable")
	m.Update(tea.KeyMsg{Type: tea.KeyRight})

	e := m.BuildEntry()
	if len(e.Cues) != 1 || e.Cues[0].GlossEN != "dog" {
		t.Fatalf("cues = %+v", e.Cues)
	}
	if l, ok := e.Lexeme("primary"); !ok || l.Lemma != "соба́ка" {
		t.Fatalf("lemma = %+v ok=%v", l, ok)
	}
	if e.Attrs["gender"].Text != "feminine" {
		t.Errorf("gender = %q, want feminine", e.Attrs["gender"].Text)
	}
	if v, ok := e.Attrs["indeclinable"]; !ok || !v.Bool {
		t.Errorf("indeclinable = %+v", v)
	}
}

func TestFormActiveIndicator(t *testing.T) {
	m := nounForm(t)

	// An empty lemma-card field is inactive.
	focusKey(m, "nominative_singular_card")
	cardRow := m.rows[m.cursor]
	if m.rowActive(cardRow) {
		t.Error("empty field should be inactive")
	}

	// A whitespace-only value is still active (populated to the database).
	typeStr(m, " ")
	if !m.rowActive(cardRow) {
		t.Error("whitespace value should be active")
	}
}

func TestFormNavigationWraps(t *testing.T) {
	m := nounForm(t)
	m.cursor = 0
	m.Update(tea.KeyMsg{Type: tea.KeyUp}) // clamp at top
	if m.cursor != 0 {
		t.Errorf("cursor moved above 0: %d", m.cursor)
	}
	for i := 0; i < len(m.rows)+5; i++ {
		m.Update(tea.KeyMsg{Type: tea.KeyDown})
	}
	if m.cursor != len(m.rows)-1 {
		t.Errorf("cursor = %d, want last row %d", m.cursor, len(m.rows)-1)
	}
}

func TestFormAddCue(t *testing.T) {
	m := nounForm(t)
	before := len(m.cueInputs)
	focusCollection(m, "cue", 0)
	// Move up to the add-cue action and activate it.
	for m.rows[m.cursor].action != "addCue" {
		m.Update(tea.KeyMsg{Type: tea.KeyDown})
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if len(m.cueInputs) != before+1 {
		t.Fatalf("cue count = %d, want %d", len(m.cueInputs), before+1)
	}
}

func TestFormSaveValidates(t *testing.T) {
	m := nounForm(t)
	// Jump to Save and activate it on an empty form.
	for m.rows[m.cursor].action != "save" {
		m.Update(tea.KeyMsg{Type: tea.KeyDown})
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if m.saved {
		t.Error("empty form should not save")
	}
	if len(m.errs) == 0 {
		t.Error("expected validation errors to be surfaced")
	}
}
