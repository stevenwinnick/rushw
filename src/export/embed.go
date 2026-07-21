// Package ankipy embeds the Python Anki exporter so the compiled binary is
// self-contained and can write the script to a temp file at export time.
package ankipy

import _ "embed"

// Script is the source of anki_export.py.
//
//go:embed anki_export.py
var Script string
