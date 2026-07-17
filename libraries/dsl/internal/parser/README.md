# dsl/internal/parser

Reads `service.yaml` into typed Go structs.

The parser is intentionally small: it expects the file to already be valid
YAML, and uses struct tags + custom unmarshallers for non-trivial fields
(e.g. `Schedule` in cronfig).

## Owner

Platform team.

## TODOs

- [ ] Move real `Parse` from scape-labs/dsl/internal/parser.
- [ ] Add `descriptor` (v0.8) and `egress` (v0.8) parsing.
