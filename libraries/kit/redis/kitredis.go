// Package redis is the lowest-level Redis/Valkey wrapper used by kit.
//
// TODO: move real code from scape-labs/kit/redis.
package redis

import "context"

// Client is the underlying go-redis handle.
//
// TODO: forward to *redis.Client.
type Client struct{}

// NewClient dials Redis at addr.
//
// TODO: support sentinel/cluster via opts.
func NewClient(_ context.Context, addr string) (*Client, error) {
	return &Client{}, nil
}

// Close releases the connection pool.
//
// TODO: implement.
func (c *Client) Close() error { return nil }
