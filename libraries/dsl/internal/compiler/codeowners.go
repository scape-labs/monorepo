package compiler

import "github.com/scape-labs/monorepo/libraries/dsl/internal/parser"

// CompileCODEOWNERS renders the .github/CODEOWNERS file for the service.
//
// TODO: include the team as the default owner; add reviewers for sensitive
// paths (/migrations, /cronfig) and per-domain overrides.
func CompileCODEOWNERS(_ *parser.Service) (string, error) {
	return "# TODO: render CODEOWNERS from service.yaml team + reviewers\n", nil
}
