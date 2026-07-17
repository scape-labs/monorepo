// Package parser reads service.yaml into typed Go structs.
//
// TODO: move real code from scape-labs/dsl/internal/parser.
package parser

import (
	"errors"

	"github.com/scape-labs/monorepo/libraries/dsl/pkg/schema"
)

// Service is the typed representation of a service.yaml file.
//
// TODO: embed schema.Service and add validation hooks (e.g. CronName unique).
type Service struct {
	schema.Service
}

// Parse decodes a service.yaml byte slice into a Service.
//
// TODO: use go.yaml.in/yaml/v3 with strict mode; reject unknown fields.
func Parse(b []byte) (*Service, error) {
	if len(b) == 0 {
		return nil, errors.New("parser: empty input")
	}
	return &Service{}, nil
}
