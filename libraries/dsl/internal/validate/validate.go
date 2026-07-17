// Package validate runs CI-side checks against a parsed service.yaml.
//
// TODO: move real code from scape-labs/dsl/internal/validate.
package validate

import (
	"github.com/scape-labs/monorepo/libraries/dsl/internal/parser"
)

// Violation is a single validation failure.
//
// TODO: add Code field for stable error codes the CI reporter can group on.
type Violation struct {
	Path    string
	Message string
}

// Validate runs every check against the parsed service and returns all
// violations found (it does not short-circuit on the first failure).
//
// TODO: implement.
func Validate(_ *parser.Service) []Violation {
	return nil
}
