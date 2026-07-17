# dsl/internal/validate

CI-side validation that runs in pull-request pipelines. Each check returns a
`[]Violation` so the caller can decide whether to fail the PR.

## Checks

| File            | Check                                                       |
| --------------- | ----------------------------------------------------------- |
| `validate.go`   | Generic schema + structural validation                      |
| `pagerduty.go`  | References a real PagerDuty schedule                        |
| `slack.go`      | References a real Slack channel                             |
| `coverage.go`   | The egress rules cover every external host the code dials   |
| `runbook.go`    | Each SLO has a matching runbook in `docs/runbooks/`         |

## Owner

Platform team / SRE.
