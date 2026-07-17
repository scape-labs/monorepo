// Package render writes codegen output to Go source files, JSON, or K8s YAML.
//
// TODO: move real code from scape-labs/codegen/internal/render.
package render

// Target identifies the output target for a render operation.
//
// TODO: replace with a typed enum.
type Target string

const (
	TargetGo  Target = "go"
	TargetJSON Target = "json"
	TargetYAML Target = "yaml"
)

// Render writes formatted output to dest.
//
// TODO: implement per-target.
func Render(_ Target, _ []byte, _ string) error {
	return nil
}
