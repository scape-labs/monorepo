// Package internal contains helpers shared across kit packages.
//
// TODO: move real internal helpers from scape-labs/kit/internal. This package
// is not part of the public surface; outside packages cannot import it.
package internal

import "context"

// Service is the lifecycle contract every kit-managed long-running component
// implements.
//
// TODO: align with kit/server.Server, kit/cron.Component, kit/ticker.Component.
type Service interface {
	// Setup is called once at start, before Run.
	Setup(ctx context.Context) error
	// Run blocks until ctx is cancelled or a fatal error occurs.
	Run(ctx context.Context) error
	// Alive reports whether the process is responding (used for /livez).
	Alive(ctx context.Context) error
	// Ready reports whether the process can serve traffic (used for /readyz).
	Ready(ctx context.Context) error
	// Close releases resources before the process exits.
	Close(ctx context.Context) error
}
