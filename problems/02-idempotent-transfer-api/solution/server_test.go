package solution

import (
	"testing"

	"github.com/nanidhaara/ai-code-eval-samples/problems/02-idempotent-transfer-api/conformance"
)

func TestReferenceSolution(t *testing.T) {
	conformance.Run(t, NewServer)
}
