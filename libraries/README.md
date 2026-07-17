# libraries/

Self-contained libraries and CLIs only — **never domain code**. Exactly two
entries (ADR 0002):

| Entry | What it is |
| --- | --- |
| [`kit/`](kit/) | Shared Go framework: server, broker, database, auth, observability, cron, config — plus the platform primitives `money`, `tenant`, `auditlog`, `idgen`. |
| [`dsl/`](dsl/) | `service.yaml` v0.8 toolchain: schema, parser, validator, compiler, and the `dsl` CLI (`cmd/dsl`). |

Adding a third entry requires an ADR. Domain code belongs in the owning
service; shared *contracts* belong in `/protos`.
