# dsl/

The scape-labs deployment DSL: a `service.yaml` per service that compiles to
Kubernetes manifests, network policies, Prometheus rules, and CODEOWNERS.

This directory is the canonical home of what used to live in `scape-labs/dsl`.

## Sub-packages

| Path                          | Purpose                                                 |
| ----------------------------- | ------------------------------------------------------- |
| `cmd/dsl/`                    | The `dsl` CLI (cobra root + subcommands)                |
| `internal/parser/`            | Parses `service.yaml` into typed structs                |
| `internal/compiler/`          | Lowers parsed AST into K8s manifests                    |
| `internal/validate/`          | CI-side checks (egress coverage, runbook, alerts)       |
| `internal/ast/`               | Typed AST for `service.yaml`                            |
| `pkg/manifest/`               | Public manifest types (Deployment, Service, NetworkPolicy) |
| `pkg/schema/`                 | Go types for v0.7 and v0.8 schema                       |
| `schemas/`                    | JSON Schema files                                       |
| `examples/`                   | Reference `service.yaml` files                          |
| `docs/`                       | Schema and migration docs                               |
| `tests/`                      | Conformance + golden tests                              |

## Owner

Platform team.

## TODOs

- [ ] Move real `dsl` CLI from scape-labs/dsl.
- [ ] Wire `internal/compiler` to emit k8s YAML via sigs.k8s.io/yaml.
- [ ] Land v0.8 schema (descriptor + egress blocks).
