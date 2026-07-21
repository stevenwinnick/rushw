package tui

import (
	tea "github.com/charmbracelet/bubbletea"

	"rushw/src/internal/domain"
)

// Update implements tea.Model.
func (m *FormModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		return m, nil
	case tea.KeyMsg:
		return m.handleKey(msg)
	}
	return m, m.routeToInput(m.rows[m.cursor], msg)
}

func (m *FormModel) handleKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	// Shift+Enter is reported by name where terminals support it.
	if msg.String() == "shift+enter" {
		m.moveCursor(-1)
		return m, nil
	}

	row := m.rows[m.cursor]
	switch msg.Type {
	case tea.KeyCtrlC, tea.KeyEsc:
		m.saved = false
		m.quit = true
		return m, tea.Quit
	case tea.KeyUp, tea.KeyShiftTab:
		m.moveCursor(-1)
		return m, nil
	case tea.KeyDown, tea.KeyTab:
		m.moveCursor(1)
		return m, nil
	case tea.KeyEnter:
		if row.kind == rowAction {
			return m.doAction(row)
		}
		m.moveCursor(1)
		return m, nil
	case tea.KeyLeft:
		if row.kind == rowEnum || row.kind == rowBool {
			m.cycle(row, -1)
			return m, nil
		}
	case tea.KeyRight:
		if row.kind == rowEnum || row.kind == rowBool {
			m.cycle(row, 1)
			return m, nil
		}
	}

	if row.kind == rowText {
		return m, m.routeToInput(row, msg)
	}
	return m, nil
}

func (m *FormModel) doAction(row focusRow) (tea.Model, tea.Cmd) {
	switch row.action {
	case "addCue":
		m.addCue()
		m.rebuildRows()
		m.cursor = m.findRow("cue", len(m.cueInputs)-1)
		m.syncFocus()
	case "addCustom":
		m.addCustom()
		m.rebuildRows()
		m.cursor = m.findRow("customKey", len(m.customKeys)-1)
		m.syncFocus()
	case "cancel":
		m.saved = false
		m.quit = true
		return m, tea.Quit
	case "save":
		return m.trySave()
	}
	return m, nil
}

func (m *FormModel) trySave() (tea.Model, tea.Cmd) {
	e := m.buildEntry()
	if err := domain.Validate(e); err != nil {
		m.setErrors(err)
		if idx := m.firstErrorRow(); idx >= 0 {
			m.cursor = idx
			m.syncFocus()
		}
		return m, nil
	}
	m.errs = map[string]string{}
	m.result = e
	m.saved = true
	m.quit = true
	return m, tea.Quit
}

func (m *FormModel) moveCursor(delta int) {
	m.cursor += delta
	if m.cursor < 0 {
		m.cursor = 0
	}
	if m.cursor > len(m.rows)-1 {
		m.cursor = len(m.rows) - 1
	}
	m.syncFocus()
}

func (m *FormModel) cycle(row focusRow, delta int) {
	n := len(row.options)
	if row.kind == rowEnum {
		m.enums[row.key] = (m.enums[row.key] + delta + n) % n
	} else {
		m.bools[row.key] = (m.bools[row.key] + delta + n) % n
	}
}

// syncFocus focuses only the text input of the current row.
func (m *FormModel) syncFocus() {
	for i := range m.cueInputs {
		m.cueInputs[i].Blur()
	}
	for k, in := range m.texts {
		in.Blur()
		m.texts[k] = in
	}
	for i := range m.customKeys {
		m.customKeys[i].Blur()
		m.customVals[i].Blur()
	}

	row := m.rows[m.cursor]
	if row.kind != rowText {
		return
	}
	switch row.collection {
	case "cue":
		m.cueInputs[row.index].Focus()
	case "customKey":
		m.customKeys[row.index].Focus()
	case "customVal":
		m.customVals[row.index].Focus()
	default:
		in := m.texts[row.key]
		in.Focus()
		m.texts[row.key] = in
	}
}

func (m *FormModel) routeToInput(row focusRow, msg tea.Msg) tea.Cmd {
	if row.kind != rowText {
		return nil
	}
	var cmd tea.Cmd
	switch row.collection {
	case "cue":
		m.cueInputs[row.index], cmd = m.cueInputs[row.index].Update(msg)
	case "customKey":
		m.customKeys[row.index], cmd = m.customKeys[row.index].Update(msg)
	case "customVal":
		m.customVals[row.index], cmd = m.customVals[row.index].Update(msg)
	default:
		in := m.texts[row.key]
		in, cmd = in.Update(msg)
		m.texts[row.key] = in
	}
	return cmd
}

func (m *FormModel) findRow(collection string, index int) int {
	for i, r := range m.rows {
		if r.collection == collection && r.index == index {
			return i
		}
	}
	return m.cursor
}

// BuildEntry constructs the domain entry from current form state. Exported for
// testing the form without running the Bubble Tea program.
func (m *FormModel) BuildEntry() *domain.Entry { return m.buildEntry() }

func (m *FormModel) buildEntry() *domain.Entry {
	e := domain.NewEntry(m.spec.Type)
	e.ID = m.entryID

	for i := range m.cueInputs {
		v := m.cueInputs[i].Value()
		if v == "" {
			continue
		}
		e.Cues = append(e.Cues, domain.Sense{ID: m.cueIDs[i], GlossEN: v})
	}

	for _, f := range m.spec.Fields {
		switch f.Role {
		case domain.RoleLemma:
			if v := m.texts[f.Key].Value(); v != "" {
				e.Lexemes = append(e.Lexemes, domain.Lexeme{Role: f.LexemeRole, Lemma: v})
			}
		case domain.RoleForm:
			if v := m.texts[f.Key].Value(); v != "" {
				e.Forms = append(e.Forms, domain.Form{Kind: f.Key, Value: v})
			}
		case domain.RoleAttribute:
			m.buildAttribute(f, e)
		}
	}

	for _, f := range m.spec.Fields {
		if f.Role != domain.RoleLemmaCard {
			continue
		}
		v := m.texts[f.Key].Value()
		if v == "" {
			continue
		}
		ref, _ := m.spec.Field(f.LemmaRefKey)
		for i := range e.Lexemes {
			if e.Lexemes[i].Role == ref.LexemeRole {
				card := v
				e.Lexemes[i].LemmaCard = &card
			}
		}
	}

	for i := range m.customKeys {
		k, v := m.customKeys[i].Value(), m.customVals[i].Value()
		if k == "" && v == "" {
			continue
		}
		e.Custom = append(e.Custom, domain.CustomField{ID: m.customIDs[i], Key: k, Value: v})
	}

	if n := m.texts["note"].Value(); n != "" {
		e.Note = &n
	}
	return e
}

func (m *FormModel) buildAttribute(f domain.FieldSpec, e *domain.Entry) {
	switch f.Kind {
	case domain.KindEnum:
		if sel := m.enums[f.Key]; sel > 0 {
			e.Attrs[f.Key] = domain.AttrValue{Text: f.Enum[sel-1]}
		}
	case domain.KindBool:
		switch m.bools[f.Key] {
		case 1:
			e.Attrs[f.Key] = domain.AttrValue{Bool: true}
		case 2:
			e.Attrs[f.Key] = domain.AttrValue{Bool: false}
		}
	default:
		if v := m.texts[f.Key].Value(); v != "" {
			e.Attrs[f.Key] = domain.AttrValue{Text: v}
		}
	}
}

func (m *FormModel) setErrors(err error) {
	m.errs = map[string]string{}
	ve, ok := err.(*domain.ValidationError)
	if !ok {
		m.errs["_"] = err.Error()
		return
	}
	for _, fe := range ve.Errors {
		m.errs[fe.Field] = fe.Message
	}
}

func (m *FormModel) firstErrorRow() int {
	for i, r := range m.rows {
		if r.kind == rowAction {
			continue
		}
		if _, ok := m.errs[r.key]; ok && r.key != "" {
			return i
		}
		if r.collection == "cue" {
			if _, ok := m.errs["production_cues"]; ok {
				return i
			}
		}
	}
	return -1
}

func indexOf(xs []string, v string) int {
	for i, x := range xs {
		if x == v {
			return i
		}
	}
	return -1
}
