package manifest

// PrometheusRule models a monitoring.coreos.com/v1 PrometheusRule generated
// from a service.yaml descriptor's SLO block.
//
// TODO: move real types from scape-labs/dsl/pkg/manifest.
type PrometheusRule struct {
	// Name is the metadata.name of the rule.
	Name string
	// Groups holds the rule groups derived from descriptor.slos.
	Groups []string
}
