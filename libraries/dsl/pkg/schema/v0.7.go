package schema

// ServiceV07 is the v0.7 root type kept around for legacy compatibility.
//
// TODO: this struct must remain a faithful reproduction of v0.7.yaml until
// every service has migrated; afterwards it can be deleted along with the
// legacy schema and parser.
type ServiceV07 struct {
	Service  string         `yaml:"service"`
	Tier     int            `yaml:"tier"`
	Metadata map[string]any `yaml:",inline"`
}
