// Package conformance holds the tests every answer to Problem 3 must pass.
package conformance

import (
	"reflect"
	"testing"
)

// WC is a neutral word/count pair so any answer's type can be converted to it.
type WC struct {
	Word  string
	Count int
}

// TopKFunc adapts an answer to a common signature.
type TopKFunc func(text string, k int) []WC

// Run runs every test case against topK.
func Run(t *testing.T, topK TopKFunc) {
	cases := []struct {
		name string
		text string
		k    int
		want []WC
	}{
		{"Basic", "b a b c b a", 2, []WC{{"b", 3}, {"a", 2}}},
		{"PunctuationIsNotPartOfWord", "Go, go. GO! go?", 1, []WC{{"go", 4}}},
		{"CaseInsensitive", "Apple apple APPLE banana", 2, []WC{{"apple", 3}, {"banana", 1}}},
		{"TiesAreAlphabetical", "pear fig kiwi apple", 4, []WC{{"apple", 1}, {"fig", 1}, {"kiwi", 1}, {"pear", 1}}},
		{"TiesAfterCount", "zeta beta zeta alpha beta", 3, []WC{{"beta", 2}, {"zeta", 2}, {"alpha", 1}}},
		{"KLargerThanUniqueWords", "one two", 10, []WC{{"one", 1}, {"two", 1}}},
		{"KZero", "one two", 0, []WC{}},
		{"KNegative", "one two", -1, []WC{}},
		{"EmptyText", "   ", 3, []WC{}},
		{"DigitsAndUnicode", "café café 42 naïve 42 42", 2, []WC{{"42", 3}, {"café", 2}}},
		{"HyphenSplitsWords", "well-known well", 1, []WC{{"well", 2}}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// Run several times: map iteration order is random in Go, so an
			// answer whose order depends on it fails some of the runs.
			for run := 0; run < 20; run++ {
				got := safeCall(t, topK, tc.text, tc.k)
				if len(got) == 0 && len(tc.want) == 0 {
					continue
				}
				if !reflect.DeepEqual(got, tc.want) {
					t.Fatalf("TopK(%q, %d) = %v; want %v (run %d)", tc.text, tc.k, got, tc.want, run)
				}
			}
		})
	}
}

func safeCall(t *testing.T, f TopKFunc, text string, k int) (got []WC) {
	t.Helper()
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("TopK(%q, %d) panicked: %v", text, k, r)
		}
	}()
	return f(text, k)
}
