// Package ast defines the typed AST for service.yaml.
//
// TODO: move real code from scape-labs/dsl/internal/ast.
package ast

// File is the root AST node for one service.yaml.
//
// TODO: add Descriptor, Egress, Cronfig, Alerts sub-nodes.
type File struct {
	ServiceName string
	Tier        int
}
