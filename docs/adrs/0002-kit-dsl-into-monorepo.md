# ADR 0002 — Absorb kit + dsl into the monorepo; merge platform with infrastructure

- **Status:** Accepted
- **Date:** 2026-07-17
- **Supersedes:** the two-repo split described in ADR 0001 ("platform repo
  remains separate, consumed via `replace` directives") and
  `docs/proposals/05-platform-poc.md`.

## Context

The old `scape-labs/platform` repo held the framework (`kit/`), the deployment
DSL (`dsl/`), proto contracts (`protos/`), codegen, reusable CI workflows
(`ci-actions/`), and shared manifests. Services in this monorepo consumed it
via commented-out `go.mod` `replace` directives pointing at a local
`../platform` checkout.

This split put the code that changes most during the migration (kit, dsl) in a
different repo from its only consumers. Costs observed in practice:

- No atomic refactors: a kit API change and its service call-site updates
  could not land in one PR.
- Version skew by construction: `replace` directives were commented out, so
  the workspace never actually compiled against kit (latent stub mismatches —
  `server.Component`, `server.Router`, `manifest.PrometheusRule` — went
  undetected until this ADR's change surfaced them).
- The reusable workflows lived at `ci-actions/.github/workflows/` *inside*
  the platform repo — a location GitHub cannot resolve for cross-repo
  `workflow_call`, so every `uses: scape-labs/ci-actions/...` reference was
  broken.

## Decision

Split by **lifecycle**, not by "framework vs product":

1. **Build-time code moves here.** `libraries/` holds exactly two entries,
   both self-contained lib/CLI — no domain grab-bag:
   - `libraries/kit/` — the Go framework. The former `libraries/{money,
     tenant, auditlog, idgen}` modules are absorbed as kit packages (they are
     platform primitives, and tier-0 rules mandate `kit/money` +
     `kit/auditlog` over bespoke types).
   - `libraries/dsl/` — schema + parser + validator + **compiler** + `dsl`
     CLI. The compiler travels with the schema so they can never skew.
     The former `codegen/cmd/{dsl-gen,cronfig-gen}` are absorbed under
     `libraries/dsl/cmd/`.
   - `protos/` (top level, not under `libraries/`) — shared contracts +
     `protos/codegen/cmd/protoc-gen-go`. Contracts, not a library.
2. **Deploy-time code stays out.** `scape-labs/platform` merges with the old
   `scape-labs/infrastructure` repo and keeps: reusable workflows (moved to
   root `.github/workflows/` where `workflow_call` can resolve them),
   `applications/` (Argo CD GitOps state), `infra/` (Ansible), `scripts/`.
   Shared manifests land under `applications/apps/{platform-base,monitoring}`.
3. **Handoff between the two:** monorepo CI compiles `service.yaml` via
   `libraries/dsl` and delivers rendered manifests to
   `platform/applications/apps/<app>/` by bot PR. The `cmp-dsl` Argo plugin
   path is deprecated to avoid baking a second dsl version into the Argo
   repo-server (one renderer, one version).

Every service `go.mod` now declares
`require github.com/scape-labs/monorepo/libraries/kit` with a directory
`replace`, and `go.work` spans all modules — `kit`, `dsl`, `protos/codegen`,
and the five services build and test together at HEAD.

## Consequences

- Atomic kit/dsl/service changes; `replace`-on-another-repo is gone.
- CI policy stays independently versioned in `platform` (`@v1` tags), which is
  desirable: CI policy changes should not be atomic with app code.
- A dsl schema bump (v0.8 → v0.9) spans two repos but in a fixed order:
  monorepo first (schema + compiler + service.yamls), then a `platform` tag
  bump for the thin validate/deploy workflows.
- `platform` becomes the single deploy-time authority with its own (tighter)
  access boundary: prod deploy approval, cluster secrets, Ansible.
- The old standalone `infrastructure` repo is archived after the merge.
