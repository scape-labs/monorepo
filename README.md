# scape-labs monorepo

> Phase 2 of the scape-labs platform migration. A single repo containing every scape-labs deployable — Go backend services and the Nuxt frontends that pair with them.

## What lives here

```
monorepo/
├── libraries/      # self-contained libs/CLIs — exactly two entries:
│   ├── kit/        #   shared Go framework (server, broker, db, money, tenant, …)
│   └── dsl/        #   service.yaml v0.8 parser + validator + compiler (CLI: cmd/dsl)
├── protos/         # shared .proto contracts + protoc codegen
├── services/       # one directory per deployable: Go backend module or Nuxt UI
│   ├── service-bulksms/      # tier 1 backend (Go)
│   ├── service-wirepay/      # tier 0 backend (Go)
│   ├── service-dura/         # tier 0 backend (Go)
│   ├── service-flow/         # tier 1 backend (Go)
│   ├── service-flow-ussd/    # tier 1 backend (Go)
│   ├── bulksms-ui/           # tier 1 frontend (Nuxt 3)
│   ├── bulksms-admin-ui/     # tier 1 frontend (Nuxt 3)
│   ├── wirepay-ui/           # tier 1 frontend (Nuxt 3)
│   ├── dura-ui/              # tier 1 frontend (Nuxt 3)
│   └── flow-ui/              # tier 1 frontend (Nuxt 3)
├── docs/           # workspace-wide architecture, ADRs, onboarding
└── .github/        # workspace-wide CI + release workflows
```

## Why UIs live under `services/`

Every directory under `services/` is a **deployable unit** with its own tier, its own `service.yaml` (backends) or its own `package.json` + Dockerfile (frontends), and its own CODEOWNERS. A Nuxt frontend is no different from a Go backend: it ships independently, has its own on-call, and owns its own tier. Putting them under one tree makes that explicit.

## Libraries policy

`libraries/` holds **self-contained libraries and CLIs only** — never domain
code. It has exactly two entries:

- `libraries/kit/` — the shared Go framework every service imports
  (`server`, `broker`, `database`, `auth`, `observability`, plus the platform
  primitives `money`, `tenant`, `auditlog`, `idgen`).
- `libraries/dsl/` — the `service.yaml` v0.8 toolchain: schema, parser,
  validator, and the compiler that turns a `service.yaml` into Kubernetes
  manifests. Ships the `dsl` CLI (`libraries/dsl/cmd/dsl`).

Both were absorbed from the old `scape-labs/platform` repo (ADR 0002), so a
kit API change and every service call-site update land in **one atomic PR** —
no cross-repo `replace` directives, no version skew.

## Relationship to the platform repo

`github.com/scape-labs/platform` is the **deploy-time** repo (merged with the
old `infrastructure` repo):

- `.github/workflows/` — reusable CI workflows this repo's CI calls
  (`reusable-go-ci`, `reusable-dsl-validate`, `reusable-ui-build`, deploys).
- `applications/` — Argo CD app-of-apps GitOps state; compiled `service.yaml`
  output lands under `applications/apps/<app>/`.
- `infra/` — Ansible inventory, roles, and cluster/server playbooks.

Build-time code (`kit/`, `dsl/`, `protos/`) lives **here**; delivery policy
and cluster state live **there**.

## Relationship to the (deleted) per-service repos

Before this monorepo existed, every service was a standalone repo under `~/workspace/scape-labs/<service>/`. Those repos have been removed; their git history has been (or will be) folded into this monorepo via `git subtree add`. Going forward, every commit to a service is a commit to this monorepo.

## Quick start

```bash
# build everything
make build

# test everything
make test

# run one service locally
cd services/service-bulksms && make run

# bring up local dev deps (Postgres, RabbitMQ, Valkey, Mailpit, OpenTelemetry)
make dev-deps
```

## Adding a new service

See [`docs/onboarding/new-service.md`](docs/onboarding/new-service.md).

## Architecture

See [`docs/architecture/system-overview.md`](docs/architecture/system-overview.md) and the ADRs in [`docs/adrs/`](docs/adrs/).
