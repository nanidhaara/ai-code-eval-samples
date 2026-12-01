//go:build aieval

// These tests are expected to FAIL. They show the bugs in the AI response.
// Run with: go test -race -tags aieval ./problems/02-idempotent-transfer-api/ai_response/
package ai_response

import (
	"testing"

	"github.com/nanidhaara/ai-code-eval-samples/problems/02-idempotent-transfer-api/conformance"
)

func TestAIResponse(t *testing.T) {
	conformance.Run(t, NewServer)
}
