# kit/server

Thin wrapper around Echo that gives every service the same opinionated HTTP
server: graceful shutdown, request ID, panic recovery, health endpoints, and
pre-wired observability middleware.

## Skill

Implements the **service-http-server** skill.

## Owner

Platform team.

## TODOs

- [ ] Wire `*echo.Echo` behind the `Server` interface.
- [ ] Add `/livez` and `/readyz` handlers driven by the `Service` lifecycle.
- [ ] Default middleware order: RequestID → Recovery → Logger → Metrics.
