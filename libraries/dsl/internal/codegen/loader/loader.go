// Package loader loads and type-checks sources for the codegen tools.
//
// TODO: move real code from scape-labs/codegen/internal/loader.
package loader

// Source is a single source file the loader has read and parsed.
//
// TODO: add AST, Imports, Errors fields.
type Source struct {
	Path    string
	Content []byte
}

// Load reads the source at path.
//
// TODO: support .go, .proto, and .yaml inputs.
func Load(path string) (*Source, error) {
	return &Source{Path: path}, nil
}
