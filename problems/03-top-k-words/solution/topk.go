// Package solution is the reference answer for Problem 3 (top-k words).
package solution

import (
	"slices"
	"strings"
	"unicode"
)

// WordCount is one word and how many times it appears.
type WordCount struct {
	Word  string
	Count int
}

// TopK returns the k most frequent words in text, most frequent first.
// Ties are broken alphabetically. A word is a run of letters or digits,
// compared case-insensitively. k <= 0 returns an empty slice.
func TopK(text string, k int) []WordCount {
	if k <= 0 {
		return []WordCount{}
	}

	// 1. Count in one pass: O(n).
	counts := make(map[string]int)
	isSep := func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) }
	for _, w := range strings.FieldsFunc(text, isSep) {
		counts[strings.ToLower(w)]++
	}

	// 2. Sort unique words: O(u log u). Order is fully defined, so the
	//    result does not depend on map iteration order.
	out := make([]WordCount, 0, len(counts))
	for w, c := range counts {
		out = append(out, WordCount{w, c})
	}
	slices.SortFunc(out, func(a, b WordCount) int {
		if a.Count != b.Count {
			return b.Count - a.Count // higher count first
		}
		return strings.Compare(a.Word, b.Word)
	})

	// 3. Never slice past the end.
	return out[:min(k, len(out))]
}
