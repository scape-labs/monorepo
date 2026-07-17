# kit/store

Generic entity store interface `Store[T any]`. Concrete implementations
live next to each service (Postgres-backed, in-memory, etc).

## Skill

Implements the **service-entity-store** skill.

## Owner

Platform team.

## TODOs

- [ ] Move real Store[T] from scape-labs/kit/store.
- [ ] Add a Postgres implementation in a sub-package.
