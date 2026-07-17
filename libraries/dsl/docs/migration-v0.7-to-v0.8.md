# Migrating service.yaml from v0.7 to v0.8

## Why migrate

v0.8 unlocks the descriptor (on-call + SLOs) and egress (default-deny
NetworkPolicy) features. Without these, a service cannot be deployed to the
new platform cluster.

## Steps

1. Add a `descriptor:` block. At minimum, `team` and `oncall`.
2. Add an `egress:` block. Start permissive (allow all) and tighten once
   `coverage.go` reports full coverage.
3. Run `dsl validate --strict` locally and in CI.
4. Cut a PR. The reusable CI workflow `reusable-dsl-validate.yml` will fail
   the PR until v0.8 is in place.

## Owner

Platform team.
