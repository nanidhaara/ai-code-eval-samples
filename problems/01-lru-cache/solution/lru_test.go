package solution

import (
	"testing"

	"github.com/nanidhaara/ai-code-eval-samples/problems/01-lru-cache/conformance"
)

func TestReferenceSolution(t *testing.T) {
	conformance.Run(t, func(n int) conformance.Cache { return New(n) })
}
