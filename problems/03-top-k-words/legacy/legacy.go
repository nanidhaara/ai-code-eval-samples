// Package legacy is the code the task asks you to debug and speed up.
// It is intentionally buggy and slow. Do not use it.
package legacy

import (
	"sort"
	"strings"
)

type WordCount struct {
	Word  string
	Count int
}

// TopK returns the k most frequent words in text.
func TopK(text string, k int) []WordCount {
	words := strings.Fields(text)
	var counts []WordCount
	for _, w := range words {
		found := false
		for i := range counts {
			if counts[i].Word == w {
				counts[i].Count++
				found = true
				break
			}
		}
		if !found {
			counts = append(counts, WordCount{w, 1})
		}
	}
	sort.Slice(counts, func(i, j int) bool { return counts[i].Count > counts[j].Count })
	return counts[:k]
}
