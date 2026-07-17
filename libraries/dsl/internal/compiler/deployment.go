// Package compiler lowers parsed service.yaml into Kubernetes manifests.
//
// TODO: move real code from scape-labs/dsl/internal/compiler.
package compiler

import (
	"github.com/scape-labs/monorepo/libraries/dsl/internal/parser"
	"github.com/scape-labs/monorepo/libraries/dsl/pkg/manifest"
)

// CompileDeployment produces the apps/v1 Deployment for the given service.
//
// TODO: implement tier-based resource requests, probes, securityContext,
// PodDisruptionBudget references, and affinity.
func CompileDeployment(_ *parser.Service) (manifest.Deployment, error) {
	return manifest.Deployment{}, nil
}
