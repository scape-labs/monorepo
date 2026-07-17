package compiler

import (
	"github.com/scape-labs/monorepo/libraries/dsl/internal/parser"
	"github.com/scape-labs/monorepo/libraries/dsl/pkg/manifest"
)

// CompilePrometheusRule produces a monitoring.coreos.com/v1 PrometheusRule
// from the descriptor.slos block of service.yaml.
//
// TODO: translate each SLO into a recording rule + multi/multirate alert.
func CompilePrometheusRule(_ *parser.Service) (manifest.PrometheusRule, error) {
	return manifest.PrometheusRule{}, nil
}
