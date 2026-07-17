# kit/

The shared Go framework that every scape-labs service depends on.

This directory is the canonical home of what used to live in `scape-labs/kit`.
It exposes small, composable building blocks (server, database, broker, auth,
observability, logging, cache, cron, feature flags, rate limiting, …) so each
service stays focused on business logic.

## Layout

| Package            | Skill it implements                                  |
| ------------------ | ---------------------------------------------------- |
| `server/`          | HTTP server wrapper around Echo                      |
| `database/`        | `sqlx`-backed Component with migrations helper       |
| `broker/`          | AMQP wrapper (rabbitmq driver + outbox)              |
| `auth/`            | JWT + API key authentication, Casbin-style authz     |
| `observability/`   | OpenTelemetry tracer + Prometheus meter              |
| `logging/`         | `log/slog` setup                                     |
| `cache/`           | Redis/Valkey wrapper with TTL helpers                |
| `cron/`            | Typed cron DSL (`cronfig`)                           |
| `feature/`         | Typed feature flags `Flag[T any]`                     |
| `ratelimit/`       | Distributed rate limiter                             |
| `migrations/`      | Goose migration runner                               |
| `store/`           | Generic entity store interface `Store[T any]`        |
| `oauth2/`          | OAuth2 client + server helpers                       |
| `redis/`           | Lower-level kitredis wrapper                         |
| `ticker/`          | Leader-elected ticker primitive                      |
| `config/`          | Typed config loading (cleanenv)                      |
| `internal/`        | Internal helpers (Service interface)                 |

## Owner

Platform team.

## TODOs

- [ ] Move the real `scape-labs/kit` code into the per-package subdirectories.
- [ ] Add per-package unit tests and benchmarks.
- [ ] Publish a v0.x tag so services can `go get` it.
