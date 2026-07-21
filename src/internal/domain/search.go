package domain

import (
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

// NormalizeForSearch folds text for accent- and case-insensitive matching: it
// decomposes characters, drops combining marks (such as the combining acute
// used for Russian stress), and lowercases the result.
func NormalizeForSearch(s string) string {
	var b strings.Builder
	for _, r := range norm.NFD.String(s) {
		if unicode.Is(unicode.Mn, r) {
			continue
		}
		b.WriteRune(unicode.ToLower(r))
	}
	return b.String()
}
