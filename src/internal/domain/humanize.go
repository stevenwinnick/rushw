package domain

import "strings"

// Humanize converts a snake_case key into a spaced, title-cased label, e.g.
// "nominative_singular" -> "Nominative Singular".
func Humanize(key string) string {
	words := strings.Split(key, "_")
	for i, w := range words {
		if w == "" {
			continue
		}
		runes := []rune(w)
		runes[0] = []rune(strings.ToUpper(string(runes[0])))[0]
		words[i] = string(runes)
	}
	return strings.Join(words, " ")
}
