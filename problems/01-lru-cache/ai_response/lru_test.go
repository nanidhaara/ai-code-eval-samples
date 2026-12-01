//go:build aieval

// These tests are expected to FAIL. They show the bugs in the AI response.
// Run with: go test -tags aieval ./problems/01-lru-cache/ai_response/
package ai_response

import (
	"testing"

	"github.com/nanidhaara/ai-code-eval-samples/problems/01-lru-cache/conformance"
)

func TestAIResponse(t *testing.T) {
	conformance.Run(t, func(n int) conformance.Cache { return New(n) })
}
