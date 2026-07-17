# kit/database

`sqlx`-backed Component with a migrations helper. Exposes `*sqlx.DB` plus
transaction utilities (`WithTx`) and a typed query helper.

## Skill

Implements the **service-database** skill.

## Owner

Platform team.

## TODOs

- [ ] Move real `database.Component` from scape-labs/kit.
- [ ] Add `WithTx(ctx, fn func(*sqlx.Tx) error) error` helper.
- [ ] Document connection-pool defaults.
