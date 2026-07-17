package server

// RequestID assigns a request id to each incoming request and surfaces it in
// the response header.
//
// TODO: implement using echo's middleware primitives; honour X-Request-ID
// header if the upstream proxy already supplied one.
func RequestID() echoMiddleware { //nolint:revive
	return func(next handler) handler { _ = next; return nil }
}

// Recovery converts panics in downstream handlers into 500 responses.
//
// TODO: implement using echo/middleware.Recover and pipe the panic into the
// slog logger with the request id from RequestID.
func Recovery() echoMiddleware {
	return func(next handler) handler { _ = next; return nil }
}

// TODO: replace these placeholder types with the real echo types once we
// decide whether to re-export or alias them.
type (
	echoMiddleware func(handler) handler
	handler        func(c echoContext)
	echoContext    interface {
		// TODO: embed only the methods middleware actually uses.
	}
)
