package solution

import (
	"strings"
	"testing"

	"github.com/nanidhaara/ai-code-eval-samples/problems/03-top-k-words/conformance"
	"github.com/nanidhaara/ai-code-eval-samples/problems/03-top-k-words/legacy"
)

func adapt(in []WordCount) []conformance.WC {
	out := make([]conformance.WC, len(in))
	for i, w := range in {
		out[i] = conformance.WC(w)
	}
	return out
}

func TestReferenceSolution(t *testing.T) {
	conformance.Run(t, func(s string, k int) []conformance.WC { return adapt(TopK(s, k)) })
}

// benchText builds a text with many distinct words, where the legacy
// nested loop is slow.
func benchText() string {
	var b strings.Builder
	for i := 0; i < 20000; i++ {
		b.WriteString("word")
		b.WriteString(string(rune('a' + i%26)))
		b.WriteString(string(rune('a' + (i/26)%26)))
		b.WriteString(string(rune('a' + (i/676)%26)))
		b.WriteString(", ")
	}
	return b.String()
}

func BenchmarkSolution(b *testing.B) {
	text := benchText()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		TopK(text, 10)
	}
}

func BenchmarkLegacy(b *testing.B) {
	text := benchText()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		legacy.TopK(text, 10)
	}
}
