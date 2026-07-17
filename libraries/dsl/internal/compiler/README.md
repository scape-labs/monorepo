# dsl/internal/compiler

Lowers parsed `service.yaml` into Kubernetes manifest objects.

Each `Compile*` function returns a typed manifest from `pkg/manifest`. The
caller is responsible for serialising to YAML and applying it.

## Owner

Platform team.

## TODOs

- [ ] Move real `CompileDeployment` from scape-labs/dsl/internal/compiler.
- [ ] Add tier-based resource defaults (tier-0 vs tier-2).
- [ ] Wire egress block → NetworkPolicy.
