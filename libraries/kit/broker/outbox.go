package broker

import "context"

// Outbox writes events to the outbox table inside the caller's DB tx, and a
// separate relay drains them to the configured broker.
//
// TODO: implement as a wrapper over the configured publisher that also
// inserts into `outbox_events` within the same transaction.
type Outbox struct{ Component *Component }

// Send enqueues an event in the outbox.
//
// TODO: accept *sqlx.Tx and insert atomically.
func (o *Outbox) Send(_ context.Context, _ string, _ []byte) error {
	return nil
}
