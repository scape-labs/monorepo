// Package server provides an opinionated HTTP server wrapper around Echo.
//
// TODO: wrap *echo.Echo, wire graceful shutdown, and integrate with the
// observability package's tracer/meter.
package server

import (
	"context"
	"errors"
)

// Server is the HTTP server primitive every kit-based service uses.
//
// TODO: hold *echo.Echo and *http.Server; expose Echo via .Router() for tests.
type Server struct {
	// addr is the listen address, e.g. ":8080".
	addr string
	// TODO: add fields: echo *echo.Echo, httpSrv *http.Server, logger *slog.Logger.
}

// NewServer constructs a Server bound to the given address.
//
// TODO: validate addr, register default middleware, expose liveness/readiness.
func NewServer(addr string) (*Server, error) {
	if addr == "" {
		return nil, errors.New("server: addr must not be empty")
	}
	return &Server{addr: addr}, nil
}

// Start blocks until the server stops or ctx is cancelled.
//
// TODO: implement graceful shutdown via errgroup.Group.
func (s *Server) Start(ctx context.Context) error {
	_ = ctx
	// TODO: return s.httpSrv.ListenAndServe() wrapped in errgroup.
	return nil
}

// Router is the route-registration surface handed to each service's Routes.
//
// TODO: back this with *echo.Echo (or echo.Group) once kit wraps Echo; keep
// services decoupled from the concrete router.
type Router interface {
	// Handle registers handler for the given method and path.
	Handle(method, path string, handler any)
}

// Component is a mountable unit of a kit-based service (HTTP routes, AMQP
// consumers, cron jobs) discovered by kit.New(...).Register(...).
//
// TODO: flesh out lifecycle hooks (Init, Start, Stop) and DI wiring.
type Component struct {
	// Name identifies the component in logs and metrics.
	Name string
}
