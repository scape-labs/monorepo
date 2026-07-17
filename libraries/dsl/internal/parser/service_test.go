package parser_test

import (
	"strings"
	"testing"

	"github.com/scape-labs/monorepo/libraries/dsl/internal/parser"
)

// TestParseValid checks that a minimal service.yaml decodes without error.
//
// TODO: replace with a table-driven test covering all fields.
func TestParseValid(t *testing.T) {
	yaml := `
service: wirepay
tier: 0
`
	if _, err := parser.Parse([]byte(strings.TrimSpace(yaml))); err != nil {
		t.Fatalf("Parse: %v", err)
	}
}
