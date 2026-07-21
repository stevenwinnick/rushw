package tui

import (
	"bufio"
	"fmt"
	"io"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"rushw/src/internal/domain"
)

// RunForm runs the interactive entry form and returns the built entry and
// whether the user chose to save.
func RunForm(spec domain.EntryTypeSpec, mode Mode, entry *domain.Entry) (*domain.Entry, bool, error) {
	m := NewForm(spec, mode, entry)
	final, err := tea.NewProgram(m).Run()
	if err != nil {
		return nil, false, err
	}
	fm := final.(*FormModel)
	e, saved := fm.Result()
	return e, saved, nil
}

// RunSelect runs a selection list and returns the chosen index (or -1).
func RunSelect(title string, options []string) (int, error) {
	m := NewSelect(title, options)
	final, err := tea.NewProgram(m).Run()
	if err != nil {
		return -1, err
	}
	return final.(*SelectModel).Chosen(), nil
}

// prompt reads a single trimmed line from r after writing a prompt to w.
func prompt(r *bufio.Reader, w io.Writer, label string) (string, error) {
	fmt.Fprint(w, label)
	line, err := r.ReadString('\n')
	if err != nil && line == "" {
		return "", err
	}
	return strings.TrimSpace(line), nil
}

// confirm reads a yes/no answer, defaulting to no.
func confirm(r *bufio.Reader, w io.Writer, label string) bool {
	ans, _ := prompt(r, w, label+" [y/N]: ")
	ans = strings.ToLower(ans)
	return ans == "y" || ans == "yes"
}
