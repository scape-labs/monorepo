// Package ticker is a leader-elected ticker primitive for kit services.
//
// TODO: move real code from scape-labs/kit/ticker.
package ticker

import "context"

// Component fires fn at the configured cadence on a single elected leader.
//
// TODO: implement leader election using Redis SET NX PX lease.
type Component struct {
	// Period is the gap between firings.
	Period string
	// Name uniquely identifies this ticker across the cluster.
	Name string
}

// Run blocks until ctx is cancelled, firing fn whenever this replica holds the
// lease.
//
// TODO: implement.
func (c *Component) Run(ctx context.Context, fn func(context.Context)) error {
	_ = ctx
	_ = fn
	return nil
}
