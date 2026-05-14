// Package count turns raw text into normalized word frequencies.
package count

import (
	"sort"
	"strings"
	"unicode"
)

// Entry is a single word and how often it appeared.
type Entry struct {
	Word  string `json:"word"`
	Count int    `json:"count"`
}

// Tokenize lowercases text and splits it on anything that is not a letter,
// a digit, an apostrophe, or a hyphen. Edge punctuation is trimmed so that
// "'quoted'" and "--dash--" still count as words.
func Tokenize(text string) []string {
	fields := strings.FieldsFunc(text, func(r rune) bool {
		return !(unicode.IsLetter(r) || unicode.IsDigit(r) || r == '\'' || r == '-')
	})
	words := make([]string, 0, len(fields))
	for _, field := range fields {
		word := strings.ToLower(strings.Trim(field, "-'"))
		if word == "" {
			continue
		}
		words = append(words, word)
	}
	return words
}

// Frequencies returns a word to occurrences map for the supplied text.
func Frequencies(text string) map[string]int {
	counts := make(map[string]int)
	for _, word := range Tokenize(text) {
		counts[word]++
	}
	return counts
}

// Top returns at most n entries ordered by count descending, then word
// ascending so repeated runs print the same thing. A negative n means all.
func Top(counts map[string]int, n int) []Entry {
	entries := make([]Entry, 0, len(counts))
	for word, c := range counts {
		entries = append(entries, Entry{Word: word, Count: c})
	}
	sort.Slice(entries, func(i, j int) bool {
		if entries[i].Count != entries[j].Count {
			return entries[i].Count > entries[j].Count
		}
		return entries[i].Word < entries[j].Word
	})
	if n >= 0 && n < len(entries) {
		entries = entries[:n]
	}
	return entries
}
