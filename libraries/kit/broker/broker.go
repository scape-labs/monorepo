// Package broker provides an AMQP abstraction over rabbitmq plus an outbox
// driver for at-least-once delivery.
//
// TODO: move real code from scape-labs/kit/broker; finalise Publisher/Consumer
// interfaces.
package broker

import "context"

// Publisher publishes a message to an exchange.
//
// TODO: make Message a struct (Body, Headers, ContentType, MessageId).
type Publisher interface {
	Publish(ctx context.Context, exchange, routingKey string, body []byte) error
}

// Consumer subscribes to a queue and invokes the handler per delivery.
//
// TODO: add Ack/Nack semantics and concurrency control.
type Consumer interface {
	Consume(ctx context.Context, queue string, handler func([]byte) error) error
}

// Component combines a Publisher and Consumer over a single driver.
//
// TODO: select driver (rabbitmq or outbox) at construction time.
type Component struct {
	// TODO: driver driver
}

// New returns a Component that uses the default driver from config.
//
// TODO: read AMQP_URL from kit/config.
func New() *Component { return &Component{} }

// Close drains in-flight messages and closes the underlying connection.
//
// TODO: implement per-driver teardown.
func (c *Component) Close() error { return nil }
