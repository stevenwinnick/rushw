// Package export renders derived cards to an Anki import file by delegating
// serialization to the embedded Python exporter. Card content is produced in
// Go; Python owns only the Anki file format.
package export

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	ankipy "rushw/src/export"
	"rushw/src/internal/cards"
)

// Defaults for the Anki note type and target deck. "Basic" is Anki's built-in
// front/back note type, so imports work without any prior setup.
const (
	DefaultNotetype = "Basic"
	DefaultDeck     = "Rushw"
)

type payload struct {
	Notetype string        `json:"notetype"`
	Deck     string        `json:"deck"`
	Cards    []payloadCard `json:"cards"`
}

type payloadCard struct {
	GUID  string `json:"guid"`
	Front string `json:"front"`
	Back  string `json:"back"`
}

// Options configures an export.
type Options struct {
	OutputPath string
	Deck       string
	Notetype   string
	// PythonBin overrides the Python interpreter (defaults to python3).
	PythonBin string
}

// Export serializes cards to an Anki import file at opts.OutputPath.
func Export(cs []cards.Card, opts Options) error {
	if opts.Deck == "" {
		opts.Deck = DefaultDeck
	}
	if opts.Notetype == "" {
		opts.Notetype = DefaultNotetype
	}
	if opts.PythonBin == "" {
		opts.PythonBin = "python3"
	}

	data, err := json.Marshal(buildPayload(cs, opts.Deck, opts.Notetype))
	if err != nil {
		return err
	}

	scriptPath, cleanup, err := writeScript()
	if err != nil {
		return err
	}
	defer cleanup()

	cmd := exec.Command(opts.PythonBin, scriptPath, "--output", opts.OutputPath)
	cmd.Stdin = bytes.NewReader(data)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("python exporter failed: %w: %s", err, stderr.String())
	}
	return nil
}

func buildPayload(cs []cards.Card, deck, notetype string) payload {
	pcs := make([]payloadCard, len(cs))
	for i, c := range cs {
		pcs[i] = payloadCard{GUID: c.GUID, Front: c.Front, Back: c.Back}
	}
	return payload{Notetype: notetype, Deck: deck, Cards: pcs}
}

// writeScript materializes the embedded Python exporter to a temp file.
func writeScript() (path string, cleanup func(), err error) {
	dir, err := os.MkdirTemp("", "rushw-export-")
	if err != nil {
		return "", nil, err
	}
	path = filepath.Join(dir, "anki_export.py")
	if err := os.WriteFile(path, []byte(ankipy.Script), 0o600); err != nil {
		os.RemoveAll(dir)
		return "", nil, err
	}
	return path, func() { os.RemoveAll(dir) }, nil
}
