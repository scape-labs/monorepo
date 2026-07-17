package observability

import "context"

// Span represents a single traced operation.
//
// TODO: wrap trace.Span and expose SetStatus / RecordError / End helpers.
type Span struct{ name string }

// Start begins a new span with the given name as a child of ctx.
//
// TODO: forward to Tracer.Start.
func (t *Tracer) Start(ctx context.Context, name string) (context.Context, *Span) {
	return ctx, &Span{name: name}
}

// End finalises the span.
//
// TODO: forward to span.End().
func (s *Span) End() {}

// PropagateInjects the current trace context into carrier for outbound calls.
//
// TODO: implement using otel propagation.TextMapPropagator.
func Propagate(_ context.Context, _ map[string]string) {}
