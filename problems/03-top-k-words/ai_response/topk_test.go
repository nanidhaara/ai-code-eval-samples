//go:build aieval

// These tests are expected to FAIL. They show the bugs in the AI response.
// Run with: go test -tags aieval ./problems/03-top-k-words/ai_response/
package ai_response

import (
	"testing"

	"github.com/nanidhaara/ai-code-eval-samples/problems/03-top-k-words/conformance"
)

func TestAIResponse(t *testing.T) {
	conformance.Run(t, func(s string, k int) []conformance.WC {
		in := TopK(s, k)
		out := make([]conformance.WC, len(in))
		for i, w := range in {
			out[i] = conformance.WC(w)
		}
		return out
	})
}
