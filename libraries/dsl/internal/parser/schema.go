package parser

import _ "embed" // TODO: load schema/v0.8.schema.json via embed.

// SchemaJSON returns the JSON schema bytes for the requested version.
//
// TODO: switch on version string and return either v0.7.schema.json or
// v0.8.schema.json from schemas/.
func SchemaJSON(version string) ([]byte, error) {
	_ = version
	return nil, nil
}
