# kit/broker

Thin AMQP abstraction with two drivers today: `rabbitmq` (active) and an
`outbox` pattern (transactional outbox over the database) for services that
need at-least-once delivery without an external broker.

## Skill

Implements the **service-message-broker** skill.

## Owner

Platform team.

## TODOs

- [ ] Move real `broker.Component` from scape-labs/kit.
- [ ] Add consumer-group support and DLQ wiring.
- [ ] Provide a `WithOutbox` decorator that writes events inside the same DB tx.
