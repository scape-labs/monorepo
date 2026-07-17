// Package logging wires log/slog with the scape-labs JSON format.
//
// TODO: move real SetupLogging from scape-labs/kit/logging.
package logging

import (
	"context"
	"log/slog"
)

// SetupLogging configures the default slog logger and returns it.
//
// TODO: read level from env (LOG_LEVEL); emit JSON to stdout; add service.name
// and deployment.environment attributes when the kit/config has them.
func SetupLogging(serviceName string) *slog.Logger {
	h := slog.NewJSONHandler(nil, &slog.HandlerOptions{Level: slog.LevelInfo})
	return slog.New(h).With(slog.String("service.name", serviceName))
}

// FromContext extracts the request-scoped logger, if any.
//
// TODO: store *slog.Logger under a private context key in middleware.
func FromContext(ctx context.Context) *slog.Logger {
	_ = ctx
	return slog.Default()
}
