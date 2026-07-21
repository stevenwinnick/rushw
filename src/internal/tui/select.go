package tui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
)

// SelectModel is a single-choice vertical list.
type SelectModel struct {
	title   string
	options []string
	cursor  int
	chosen  int
}

// NewSelect builds a selection model.
func NewSelect(title string, options []string) *SelectModel {
	return &SelectModel{title: title, options: options, chosen: -1}
}

// Init implements tea.Model.
func (m *SelectModel) Init() tea.Cmd { return nil }

// Update implements tea.Model.
func (m *SelectModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	key, ok := msg.(tea.KeyMsg)
	if !ok {
		return m, nil
	}
	switch key.Type {
	case tea.KeyCtrlC, tea.KeyEsc:
		m.chosen = -1
		return m, tea.Quit
	case tea.KeyUp, tea.KeyShiftTab:
		if m.cursor > 0 {
			m.cursor--
		}
	case tea.KeyDown, tea.KeyTab:
		if m.cursor < len(m.options)-1 {
			m.cursor++
		}
	case tea.KeyEnter:
		m.chosen = m.cursor
		return m, tea.Quit
	}
	return m, nil
}

// View implements tea.Model.
func (m *SelectModel) View() string {
	var b strings.Builder
	fmt.Fprintf(&b, "%s\n\n", styleHeader.Render(m.title))
	for i, opt := range m.options {
		if i == m.cursor {
			fmt.Fprintf(&b, "%s\n", styleCursor.Render("> "+opt))
		} else {
			fmt.Fprintf(&b, "  %s\n", opt)
		}
	}
	b.WriteString("\n" + styleHint.Render("up/down: move  |  enter: select  |  esc: back") + "\n")
	return b.String()
}

// Chosen returns the selected index, or -1 if canceled.
func (m *SelectModel) Chosen() int { return m.chosen }
