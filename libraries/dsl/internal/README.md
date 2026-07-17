# dsl/internal/

Internal packages for the dsl compiler. Not part of the public API.

## Layout

- `parser/`   — reads `service.yaml` into typed Go structs
- `compiler/` — lowers parsed AST into K8s manifest objects
- `validate/` — CI-side checks (egress coverage, runbook, alerts)
- `ast/`      — typed AST nodes used by parser and compiler

## Owner

Platform team.
