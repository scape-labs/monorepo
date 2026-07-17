# dsl/schemas/

JSON Schema files for each version of `service.yaml`.

- `v0.7.schema.json` — legacy schema, kept for backward compatibility.
- `v0.8.schema.json` — current schema; adds `descriptor` and `egress` blocks.

## Owner

Platform team.

## TODOs

- [ ] Replace stub JSON with real schemas generated from the Go types in
  `pkg/schema/`.
- [ ] Add `$id` URLs and `additionalProperties: false` everywhere.
