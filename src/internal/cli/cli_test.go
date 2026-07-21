package cli

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

var idRE = regexp.MustCompile(`[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}`)

// run executes the command tree with the given args and stdin, returning
// combined output. All runs in a test share one database via --db.
func run(t *testing.T, dbFile, stdin string, args ...string) (string, error) {
	t.Helper()
	root := newRootCmd()
	var out strings.Builder
	root.SetOut(&out)
	root.SetErr(&out)
	root.SetIn(strings.NewReader(stdin))
	root.SetArgs(append([]string{"--db", dbFile}, args...))
	err := root.Execute()
	return out.String(), err
}

func TestNonInteractiveFlow(t *testing.T) {
	dbFile := filepath.Join(t.TempDir(), "cli.db")
	nounJSON := `{"type":"noun","production_cues":["dog"],"nominative_singular":"соба́ка","genitive_singular":"соба́ки"}`

	out, err := run(t, dbFile, nounJSON, "add", "noun", "--stdin")
	if err != nil {
		t.Fatalf("add: %v (%s)", err, out)
	}
	id := idRE.FindString(out)
	if id == "" {
		t.Fatalf("no id in add output: %q", out)
	}

	// find ignores stress marks.
	out, err = run(t, dbFile, "", "find", "собака")
	if err != nil || !strings.Contains(out, id) {
		t.Fatalf("find: %v output=%q", err, out)
	}

	out, err = run(t, dbFile, "", "preview-cards", id)
	if err != nil || !strings.Contains(out, "Genitive Singular of dog") {
		t.Fatalf("preview-cards: %v output=%q", err, out)
	}

	if _, err := exec.LookPath("python3"); err == nil {
		outFile := filepath.Join(t.TempDir(), "out.txt")
		out, err = run(t, dbFile, "", "export", "-o", outFile)
		if err != nil {
			t.Fatalf("export: %v output=%q", err, out)
		}
		data, err := os.ReadFile(outFile)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(data), "соба́ки") || !strings.Contains(string(data), "#guid column:1") {
			t.Errorf("export file missing expected content:\n%s", data)
		}
	}

	out, err = run(t, dbFile, "", "delete", id, "--yes")
	if err != nil || !strings.Contains(out, "Deleted") {
		t.Fatalf("delete: %v output=%q", err, out)
	}
}

func TestAddValidationError(t *testing.T) {
	dbFile := filepath.Join(t.TempDir(), "cli.db")
	// Missing required nominative_singular.
	_, err := run(t, dbFile, `{"type":"noun","production_cues":["dog"]}`, "add", "noun", "--stdin")
	if err == nil {
		t.Fatal("expected validation error for incomplete noun")
	}
}
