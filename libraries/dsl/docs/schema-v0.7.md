# service.yaml v0.7 (legacy)

The v0.7 schema is the legacy `service.yaml` format used before the
`descriptor` and `egress` blocks were introduced. Every service must migrate
to v0.8 — see `migration-v0.7-to-v0.8.md`.

## Top-level fields

| Field    | Type    | Required | Notes                          |
| -------- | ------- | -------- | ------------------------------ |
| `service`| string  | yes      | Kebab-case service name        |
| `tier`   | integer | yes      | 0, 1, or 2                     |

## Owner

Platform team.
