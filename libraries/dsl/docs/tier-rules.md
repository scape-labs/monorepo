# Tier rules

Every service declares a `tier` (0, 1, or 2). The tier drives resource
defaults, SLO expectations, and on-call rotation depth.

## Tier 0 — Critical

- Resource requests tuned per-service, not via defaults.
- 24/7 on-call (PagerDuty schedule with at least 2 people).
- SLO target ≥ 99.9 %.
- Mandatory egress block; default-deny NetworkPolicy.

## Tier 1 — Important

- Generic resource requests + burst credits.
- Business-hours on-call; nightly paging for severity-1 only.
- SLO target ≥ 99 %.
- Mandatory egress block.

## Tier 2 — Internal

- Smallest resource requests.
- Best-effort on-call; no PagerDuty schedule required.
- SLO target is informational.
- Egress block optional; defaults to allow-all inside the cluster.

## Owner

Platform team / SRE.
