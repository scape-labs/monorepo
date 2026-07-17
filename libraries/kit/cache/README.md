# kit/cache

Redis/Valkey wrapper exposing a `Cache` interface with typed get/set helpers
and TTL utilities.

## Skill

Implements the **service-cache** skill.

## Owner

Platform team.

## TODOs

- [ ] Move real `cache.Component` from scape-labs/kit.
- [ ] Add `SetNX` for distributed locks.
- [ ] Add Lua-script support for atomic operations.
