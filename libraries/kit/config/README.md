# kit/config

Typed config loading built on `cleanenv`. Each service declares a struct of
expected fields and `Load` fills it from env + YAML.

## Skill

Implements the **service-config** skill.

## Owner

Platform team.

## TODOs

- [ ] Move real Load from scape-labs/kit/config.
- [ ] Document precedence (env > YAML > defaults).
