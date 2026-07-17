package parser

import "github.com/scape-labs/monorepo/libraries/dsl/pkg/schema"

// ParseDescriptor parses the v0.8 `descriptor:` block of a service.yaml.
//
// TODO: implement strict YAML decoding and reject unknown descriptor fields.
func ParseDescriptor(b []byte) (schema.Descriptor, error) {
	_ = b
	return schema.Descriptor{}, nil
}
