// Package schema holds the Go types for each version of service.yaml.
//
// TODO: move real types from scape-labs/dsl/pkg/schema; align yaml tags with
// schemas/v0.8.schema.json.
package schema

// Service is the v0.8 root type for a service.yaml file.
//
// TODO: every field below should be tagged with `yaml:""` and documented.
type Service struct {
	Service    string         `yaml:"service"`
	Tier       int            `yaml:"tier"`
	Descriptor Descriptor     `yaml:"descriptor"`
	Egress     []EgressRule   `yaml:"egress"`
	Metadata   map[string]any `yaml:",inline"`
}

// Descriptor is the v0.8 ownership + ownership block.
//
// TODO: add OnCall, RunbookURL, SlackChannel, SLOs.
type Descriptor struct {
	Team       string  `yaml:"team"`
	OnCall     string  `yaml:"oncall"`
	SLOs       []SLO   `yaml:"slos"`
	SlackChan  string  `yaml:"slack_channel"`
	RunbookURL string  `yaml:"runbook_url"`
}

// EgressRule declares an outbound destination the service is allowed to talk
// to. Anything not declared here is denied by the default NetworkPolicy.
//
// TODO: add Port, Protocol, Notes; validate Targets format.
type EgressRule struct {
	Name    string   `yaml:"name"`
	Targets []string `yaml:"targets"`
}

// SLO describes one Service Level Objective for the service.
//
// TODO: align with the OpenSLO spec.
type SLO struct {
	Name           string  `yaml:"name"`
	Description    string  `yaml:"description"`
	SLI            string  `yaml:"sli"`
	Objective      float64 `yaml:"objective"`
	Window         string  `yaml:"window"`
}
