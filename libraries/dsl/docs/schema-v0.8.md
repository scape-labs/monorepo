# service.yaml v0.8

The current `service.yaml` format. v0.8 introduces two new top-level blocks:

## `descriptor`

Ownership and observability metadata. Required.

| Sub-field       | Type   | Required | Notes                                   |
| --------------- | ------ | -------- | --------------------------------------- |
| `team`          | string | yes      | Owning team                             |
| `oncall`        | string | yes      | PagerDuty schedule ID                   |
| `slack_channel` | string | no       | Default `#channel` for alerts           |
| `runbook_url`   | URL    | no       | Per-service runbook index               |
| `slos`          | list   | no       | Each SLO has name/sli/objective/window  |

## `egress`

List of named outbound rules. Anything not declared here is denied by the
default NetworkPolicy.

| Sub-field | Type   | Notes                                          |
| --------- | ------ | ---------------------------------------------- |
| `name`    | string | Unique within the file                         |
| `targets` | list   | FQDNs, CIDRs, or shortcuts (`vault:`, `kafka:`) |

## Owner

Platform team.
