# kit/ticker

Leader-elected ticker primitive. Only one replica of a service fires each
tick, decided by a Redis lease; the others idle. Pairs naturally with
`kit/cron`.

## Skill

Implements the **service-ticker** skill.

## Owner

Platform team.

## TODOs

- [ ] Move real Component from scape-labs/kit/ticker.
- [ ] Document jitter/back-off.
