// Package ai_response holds the response under evaluation for Problem 3.
// It contains deliberate bugs. Do not use it.
package ai_response

import (
	"sort"
	"strings"
)

type WordCount struct {
	Word  string
	Count int
}

func TopK(text string, k int) []WordCount {
	counts := make(map[string]int)
	for _, w := range strings.Fields(text) {
		w = strings.ToLower(strings.Trim(w, ".,!?;:\"'"))
		if w != "" {
			counts[w]++
		}
	}

	result := make([]WordCount, 0, len(counts))
	for w, c := range counts {
		result = append(result, WordCount{w, c})
	}
	sort.Slice(result, func(i, j int) bool {
		return result[i].Count > result[j].Count
	})

	if k > len(result) {
		k = len(result)
	}
	return result[:k]
}
