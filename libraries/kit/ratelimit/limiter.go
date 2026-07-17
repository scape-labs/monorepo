// Package ratelimit is a Redis-backed distributed rate limiter.
//
// TODO: move real code from scape-labs/kit/ratelimit.
package ratelimit

import "context"

// Limiter is the rate-limiter surface kit services depend on.
//
// TODO: add Reserve / Wait helpers in addition to Acquire.
type Limiter struct {
	// rps is the sustained requests-per-second budget per key.
	rps int
}

// New returns a Limiter with the given requests-per-second budget.
//
// TODO: dial Redis from kit/cache.Component.
func New(rps int) *Limiter { return &Limiter{rps: rps} }

// Acquire attempts to take one token for key. Returns an error when the
// bucket is empty.
//
// TODO: implement using a Lua script for atomicity.
func (l *Limiter) Acquire(ctx context.Context, key string) error {
	_ = ctx
	_ = key
	_ = l.rps
	return nil
}
