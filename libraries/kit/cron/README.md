# kit/cron

Typed cron DSL ("cronfig") — every scheduled job is a struct literal the
compiler can validate, not an opaque cron string hidden in YAML.

## Skill

Implements the **service-cron** skill.

## Owner

Platform team.

## TODOs

- [ ] Move real `cronfig` package from scape-labs/kit.
- [ ] Wire robyx/cron expression parsing.
- [ ] Add FailureSemantics: skip-next, retry, alert-only.
