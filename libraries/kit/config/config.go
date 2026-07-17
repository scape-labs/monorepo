// Package config loads typed configuration for kit services.
//
// TODO: move real Load from scape-labs/kit/config.
package config

import (
	"context"
	"errors"
)

// Loader loads a typed config struct from env + YAML.
//
// TODO: back with cleanenv; surface schema errors.
type Loader struct{}

// New returns a Loader configured with the supplied YAML path.
//
// TODO: support multiple paths and remote config sources.
func New(_ string) *Loader { return &Loader{} }

// Load fills cfg from the loader's sources.
//
// TODO: implement.
func (l *Loader) Load(_ context.Context, cfg any) error {
	_ = cfg
	return errors.New("config: not implemented")
}
