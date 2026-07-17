package compiler

import (
	"github.com/scape-labs/monorepo/libraries/dsl/internal/parser"
	"github.com/scape-labs/monorepo/libraries/dsl/pkg/manifest"
)

// CompileNetworkPolicy produces the networking.k8s.io/v1 NetworkPolicy from
// the egress block of service.yaml.
//
// TODO: translate each EgressRule into an egress section; merge with the
// default-deny baseline in manifests/base/network-policies.yaml.
func CompileNetworkPolicy(_ *parser.Service) (manifest.NetworkPolicy, error) {
	return manifest.NetworkPolicy{}, nil
}
