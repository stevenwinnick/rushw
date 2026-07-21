package tui

import (
	"fmt"
	"sort"
	"strings"

	"rushw/src/internal/domain"
)

// View implements tea.Model.
func (m *FormModel) View() string {
	var b strings.Builder

	verb := "Add"
	if m.mode == ModeEdit {
		verb = "Edit"
	}
	fmt.Fprintf(&b, "%s\n\n", styleHeader.Render(fmt.Sprintf("%s %s entry", verb, domain.Humanize(m.spec.UserName))))

	firstForm := m.firstFormRow()
	for i, row := range m.rows {
		if i == firstForm {
			b.WriteString("\n" + styleHeader.Render("Forms") + "\n")
		}
		b.WriteString(m.renderRow(i, row))
		b.WriteByte('\n')
	}

	if hint := m.rows[m.cursor].hint; hint != "" {
		b.WriteString("\n" + styleHint.Render(hint) + "\n")
	}

	if len(m.errs) > 0 {
		b.WriteString("\n" + styleError.Render("Please fix:") + "\n")
		for _, line := range m.errorLines() {
			b.WriteString(styleError.Render("  - "+line) + "\n")
		}
	}

	b.WriteString("\n" + styleHint.Render("up/down or enter/shift+enter: move  |  type: edit  |  left/right: choose  |  esc: cancel") + "\n")
	return b.String()
}

func (m *FormModel) renderRow(i int, row focusRow) string {
	cursor := "  "
	if i == m.cursor {
		cursor = styleCursor.Render("> ")
	}

	if row.kind == rowAction {
		return cursor + m.renderAction(i, row)
	}

	label := row.label
	if row.required {
		label += "*"
	}
	if _, bad := m.errs[row.key]; bad && row.key != "" {
		label = styleError.Render(label)
	}

	return fmt.Sprintf("%s%s %s: %s", cursor, m.activeMark(row), label, m.renderValue(row))
}

func (m *FormModel) renderAction(i int, row focusRow) string {
	if row.action == "save" || row.action == "cancel" {
		if i == m.cursor {
			return styleButtonOn.Render(row.label)
		}
		return styleButton.Render(row.label)
	}
	if i == m.cursor {
		return styleCursor.Render(row.label)
	}
	return styleInactive.Render(row.label)
}

// activeMark shows whether a field will be written to the database.
func (m *FormModel) activeMark(row focusRow) string {
	if m.rowActive(row) {
		return styleActive.Render("●")
	}
	return styleInactive.Render("○")
}

func (m *FormModel) rowActive(row focusRow) bool {
	switch row.kind {
	case rowText:
		return m.inputValue(row) != ""
	case rowEnum:
		return m.enums[row.key] > 0
	case rowBool:
		return m.bools[row.key] > 0
	}
	return false
}

func (m *FormModel) renderValue(row focusRow) string {
	switch row.kind {
	case rowText:
		return m.inputView(row)
	case rowEnum:
		return styleActive.Render("< " + row.options[m.enums[row.key]] + " >")
	case rowBool:
		return styleActive.Render("< " + row.options[m.bools[row.key]] + " >")
	}
	return ""
}

func (m *FormModel) inputView(row focusRow) string {
	switch row.collection {
	case "cue":
		return m.cueInputs[row.index].View()
	case "customKey":
		return m.customKeys[row.index].View()
	case "customVal":
		return m.customVals[row.index].View()
	default:
		return m.texts[row.key].View()
	}
}

func (m *FormModel) inputValue(row focusRow) string {
	switch row.collection {
	case "cue":
		return m.cueInputs[row.index].Value()
	case "customKey":
		return m.customKeys[row.index].Value()
	case "customVal":
		return m.customVals[row.index].Value()
	default:
		return m.texts[row.key].Value()
	}
}

func (m *FormModel) firstFormRow() int {
	for i, r := range m.rows {
		if f, ok := m.spec.Field(r.key); ok && f.Section == domain.SectionForms {
			return i
		}
	}
	return -1
}

func (m *FormModel) errorLines() []string {
	keys := make([]string, 0, len(m.errs))
	for k := range m.errs {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	lines := make([]string, 0, len(keys))
	for _, k := range keys {
		lines = append(lines, fmt.Sprintf("%s: %s", domain.Humanize(k), m.errs[k]))
	}
	return lines
}
