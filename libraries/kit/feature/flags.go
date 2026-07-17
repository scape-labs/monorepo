// Package feature provides typed feature flags for kit services.
//
// TODO: move real Flag[T] from scape-labs/kit/feature.
package feature

// Flag is a typed feature flag. The zero value defaults to Off.
//
// TODO: add Enabled() and Value() accessors; back with kit/config.
type Flag[T any] struct {
	name    string
	def     T
	enabled bool
	value   T
}

// New returns a Flag with the given name and default.
//
// TODO: register the flag in a process-wide registry so reloads reach all sites.
func New[T any](name string, def T) Flag[T] {
	return Flag[T]{name: name, def: def, value: def}
}

// Enabled reports whether the flag is on.
//
// TODO: look up in the in-memory registry.
func (f Flag[T]) Enabled() bool { return f.enabled }

// Value returns the current value of the flag.
//
// TODO: look up in the in-memory registry; fall back to def.
func (f Flag[T]) Value() T { return f.value }
