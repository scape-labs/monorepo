// Package cache is a Redis/Valkey wrapper used by kit services.
//
// TODO: move real Component from scape-labs/kit/cache; finalise TTL helpers.
package cache

import (
	"context"
	"time"
)

// Cache is the minimal surface most callers need.
//
// TODO: back this with go-redis/v9; consider aliasing for valkey.
type Cache interface {
	Get(ctx context.Context, key string) ([]byte, error)
	Set(ctx context.Context, key string, value []byte, ttl time.Duration) error
	Del(ctx context.Context, keys ...string) error
}

// Component is the lifecycle-aware Cache for a kit service.
//
// TODO: add Close() and connection-pool config.
type Component struct {
	// TODO: embed *redis.Client.
	Cache Cache
}

// New dials the configured Redis/Valkey instance.
//
// TODO: read REDIS_URL from kit/config; support sentinel/cluster.
func New(_ context.Context, addr string) (*Component, error) {
	return &Component{}, nil
}

// WithTTL is a convenience wrapper around Set that fills in a default TTL.
//
// TODO: implement.
func (c *Component) WithTTL(_ context.Context, _ string, _ []byte) error {
	return nil
}
