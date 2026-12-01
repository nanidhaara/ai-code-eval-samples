//go:build aieval

// The legacy code fails the conformance tests. This shows the bugs to fix.
// Run with: go test -tags aieval ./problems/03-top-k-words/legacy/
package legacy

import (
	"testing"

	"github.com/nanidhaara/ai-code-eval-samples/problems/03-top-k-words/conformance"
)

func TestLegacy(t *testing.T) {
	conformance.Run(t, func(s string, k int) []conformance.WC {
		in := TopK(s, k)
		out := make([]conformance.WC, len(in))
		for i, w := range in {
			out[i] = conformance.WC(w)
		}
		return out
	})
}
