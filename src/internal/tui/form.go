// Package tui implements the interactive terminal interface: a menu and a
// form-style entry editor built on Bubble Tea.
package tui

import (
	"fmt"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"rushw/src/internal/domain"
)

// Mode distinguishes creating a new entry from editing an existing one.
type Mode int

const (
	ModeAdd Mode = iota
	ModeEdit
)

const (
	noneOption  = "(none)"
	unsetOption = "(unset)"
)

var (
	styleCursor   = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("205"))
	styleActive   = lipgloss.NewStyle().Foreground(lipgloss.Color("42"))
	styleInactive = lipgloss.NewStyle().Foreground(lipgloss.Color("240"))
	styleError    = lipgloss.NewStyle().Foreground(lipgloss.Color("196"))
	styleHeader   = lipgloss.NewStyle().Bold(true).Underline(true)
	styleHint     = lipgloss.NewStyle().Italic(true).Foreground(lipgloss.Color("244"))
	styleButton   = lipgloss.NewStyle().Padding(0, 2)
	styleButtonOn = lipgloss.NewStyle().Padding(0, 2).Bold(true).Reverse(true)
)

type rowKind int

const (
	rowText rowKind = iota
	rowEnum
	rowBool
	rowAction
)

// focusRow is one navigable line in the form. It references the underlying
// editable state by key/collection rather than by pointer so the row list can
// be rebuilt freely.
type focusRow struct {
	kind       rowKind
	label      string
	key        string // field key (scalar/enum/bool)
	collection string // "cue", "customKey", "customVal", or ""
	index      int    // index within a collection
	options    []string
	action     string // "addCue", "addCustom", "save", "cancel"
	required   bool
	hint       string
}

// FormModel is the Bubble Tea model for creating or editing one entry.
type FormModel struct {
	spec domain.EntryTypeSpec
	mode Mode

	entryID string

	cueInputs []textinput.Model
	cueIDs    []string

	texts map[string]textinput.Model // lemma/lemmaCard/form/attr-text/note
	enums map[string]int             // selected option index
	bools map[string]int             // 0 unset, 1 yes, 2 no

	customKeys []textinput.Model
	customVals []textinput.Model
	customIDs  []string

	rows   []focusRow
	cursor int

	errs   map[string]string
	saved  bool
	result *domain.Entry
	quit   bool
	width  int
}

// NewForm builds a form model. For ModeEdit, entry must be a loaded entry
// whose child ids are preserved on save.
func NewForm(spec domain.EntryTypeSpec, mode Mode, entry *domain.Entry) *FormModel {
	m := &FormModel{
		spec:  spec,
		mode:  mode,
		texts: map[string]textinput.Model{},
		enums: map[string]int{},
		bools: map[string]int{},
		errs:  map[string]string{},
	}

	for _, f := range spec.Fields {
		switch f.Role {
		case domain.RoleLemma, domain.RoleLemmaCard, domain.RoleForm:
			m.texts[f.Key] = newInput()
		case domain.RoleAttribute:
			switch f.Kind {
			case domain.KindEnum:
				m.enums[f.Key] = 0
			case domain.KindBool:
				m.bools[f.Key] = 0
			default:
				m.texts[f.Key] = newInput()
			}
		}
	}
	m.texts["note"] = newInput()

	if entry != nil {
		m.entryID = entry.ID
		m.load(entry)
	}
	if len(m.cueInputs) == 0 {
		m.addCue()
	}

	m.rebuildRows()
	m.cursor = 0
	m.syncFocus()
	return m
}

func newInput() textinput.Model {
	ti := textinput.New()
	ti.Prompt = ""
	return ti
}

// load populates form state from an existing entry.
func (m *FormModel) load(e *domain.Entry) {
	for _, c := range e.Cues {
		in := newInput()
		in.SetValue(c.GlossEN)
		m.cueInputs = append(m.cueInputs, in)
		m.cueIDs = append(m.cueIDs, c.ID)
	}
	for _, f := range m.spec.Fields {
		switch f.Role {
		case domain.RoleLemma:
			if l, ok := e.Lexeme(f.LexemeRole); ok {
				m.setText(f.Key, l.Lemma)
			}
		case domain.RoleLemmaCard:
			ref, _ := m.spec.Field(f.LemmaRefKey)
			if l, ok := e.Lexeme(ref.LexemeRole); ok && l.LemmaCard != nil {
				m.setText(f.Key, *l.LemmaCard)
			}
		case domain.RoleForm:
			for _, fm := range e.Forms {
				if fm.Kind == f.Key {
					m.setText(f.Key, fm.Value)
				}
			}
		case domain.RoleAttribute:
			v, ok := e.Attrs[f.Key]
			if !ok {
				continue
			}
			switch f.Kind {
			case domain.KindEnum:
				m.enums[f.Key] = indexOf(f.Enum, v.Text) + 1 // +1 for the leading none option
			case domain.KindBool:
				if v.Bool {
					m.bools[f.Key] = 1
				} else {
					m.bools[f.Key] = 2
				}
			default:
				m.setText(f.Key, v.Text)
			}
		}
	}
	if e.Note != nil {
		m.setText("note", *e.Note)
	}
	for _, c := range e.Custom {
		k, val := newInput(), newInput()
		k.SetValue(c.Key)
		val.SetValue(c.Value)
		m.customKeys = append(m.customKeys, k)
		m.customVals = append(m.customVals, val)
		m.customIDs = append(m.customIDs, c.ID)
	}
}

func (m *FormModel) setText(key, val string) {
	in := m.texts[key]
	in.SetValue(val)
	m.texts[key] = in
}

func (m *FormModel) addCue() {
	m.cueInputs = append(m.cueInputs, newInput())
	m.cueIDs = append(m.cueIDs, "")
}

func (m *FormModel) addCustom() {
	m.customKeys = append(m.customKeys, newInput())
	m.customVals = append(m.customVals, newInput())
	m.customIDs = append(m.customIDs, "")
}

// rebuildRows regenerates the ordered navigable row list from current state.
func (m *FormModel) rebuildRows() {
	var rows []focusRow

	for i := range m.cueInputs {
		rows = append(rows, focusRow{kind: rowText, label: fmt.Sprintf("Production Cue %d", i+1),
			collection: "cue", index: i, required: i == 0, hint: "English prompt you want to produce"})
	}
	rows = append(rows, focusRow{kind: rowAction, label: "+ Add production cue", action: "addCue"})

	for _, f := range m.spec.Fields {
		if f.Section == "" {
			rows = append(rows, m.fieldRow(f))
		}
	}
	rows = append(rows, m.formFieldRows()...)

	for i := range m.customKeys {
		rows = append(rows, focusRow{kind: rowText, label: fmt.Sprintf("Custom %d Key", i+1), collection: "customKey", index: i})
		rows = append(rows, focusRow{kind: rowText, label: fmt.Sprintf("Custom %d Value", i+1), collection: "customVal", index: i})
	}
	rows = append(rows, focusRow{kind: rowAction, label: "+ Add custom field", action: "addCustom"})

	rows = append(rows, focusRow{kind: rowText, label: "Note", key: "note"})

	rows = append(rows,
		focusRow{kind: rowAction, label: "Cancel", action: "cancel"},
		focusRow{kind: rowAction, label: "Save", action: "save"},
	)
	m.rows = rows
	if m.cursor >= len(rows) {
		m.cursor = len(rows) - 1
	}
}

func (m *FormModel) fieldRow(f domain.FieldSpec) focusRow {
	switch {
	case f.Role == domain.RoleAttribute && f.Kind == domain.KindEnum:
		return focusRow{kind: rowEnum, label: f.Label(), key: f.Key, required: f.Required,
			options: append([]string{noneOption}, f.Enum...), hint: f.UINote}
	case f.Role == domain.RoleAttribute && f.Kind == domain.KindBool:
		return focusRow{kind: rowBool, label: f.Label(), key: f.Key,
			options: []string{unsetOption, "yes", "no"}, hint: f.UINote}
	default:
		return focusRow{kind: rowText, label: f.Label(), key: f.Key, required: f.Required, hint: f.UINote}
	}
}

func (m *FormModel) formFieldRows() []focusRow {
	var rows []focusRow
	for _, f := range m.spec.Fields {
		if f.Section == domain.SectionForms {
			rows = append(rows, m.fieldRow(f))
		}
	}
	return rows
}

// Init implements tea.Model.
func (m *FormModel) Init() tea.Cmd { return textinput.Blink }

// Result returns the built entry and whether the user saved.
func (m *FormModel) Result() (*domain.Entry, bool) { return m.result, m.saved }
