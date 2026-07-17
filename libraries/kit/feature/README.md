# kit/feature

Typed feature flags. A flag is `Flag[T]` so misuses like
`flag.String()` vs `flag.Bool()` fail at compile time.

## Skill

Implements the **service-feature-flags** skill.

## Owner

Platform team.

## TODOs

- [ ] Move real Flag[T] type from scape-labs/kit/feature.
- [ ] Wire dynamic reload from configmap.
