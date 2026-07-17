package broker

import "context"

// rabbitmqDriver is the AMQP 0.9.1 implementation backed by rabbitmq.
//
// TODO: implement using github.com/rabbitmq/amqp091-go; map Conn/Channel
// lifecycle into Component.Close().
type rabbitmqDriver struct{ url string }

// init registers the rabbitmq driver under the name "rabbitmq".
//
// TODO: call drivers.Register("rabbitmq", ...) from an init() block.
func init() {
	_ = func(_ context.Context, _ string) error { return nil }
}
