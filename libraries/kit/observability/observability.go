// Package observability wires OpenTelemetry tracing and Prometheus metrics.
//
// TODO: move real code from scape-labs/kit/observability; set up OTLP
// exporters using kit/config.
package observability

import "context"

// Tracer is the OTel tracer handle.
//
// TODO: wrap trace.TracerProvider.Tracer.
type Tracer struct{ name string }

// Meter is the OTel meter handle for Prom metrics.
//
// TODO: wrap otel.Meter.
type Meter struct{ name string }

// Provider groups a Tracer and Meter for a single service.
//
// TODO: add Shutdown(ctx) to flush spans and metrics.
type Provider struct {
	Tracer Tracer
	Meter  Meter
}

// New initialises tracing and metrics using the supplied service name.
//
// TODO: read OTLP endpoint and resource attributes from env.
func New(_ context.Context, serviceName string) (*Provider, error) {
	return &Provider{
		Tracer: Tracer{name: serviceName},
		Meter:  Meter{name: serviceName},
	}, nil
}
