package parser

import "github.com/scape-labs/monorepo/libraries/dsl/pkg/schema"

// ParseEgress parses the v0.8 `egress:` block of a service.yaml.
//
// TODO: enforce that every rule has a unique Name and that Targets are
// well-formed (FQDN, CIDR, or `vault:` / `kafka:` shortcut).
func ParseEgress(b []byte) ([]schema.EgressRule, error) {
	_ = b
	return nil, nil
}
