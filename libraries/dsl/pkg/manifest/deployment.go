// Package manifest exposes typed Kubernetes manifest structs.
//
// TODO: move real types from scape-labs/dsl/pkg/manifest.
package manifest

// Deployment is the apps/v1 Deployment produced by the compiler.
//
// TODO: embed a minimal subset of appsv1.DeploymentSpec instead of duplicating
// fields.
type Deployment struct {
	Name      string
	Namespace string
	Image     string
	Replicas  int32
}
