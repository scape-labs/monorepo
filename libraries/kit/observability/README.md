# kit/observability

OpenTelemetry tracer + Prometheus meter, pre-wired with the scape-labs
resource attributes (service.name, service.namespace, deployment.environment).

## Skill

Implements the **service-observability** skill.

## Owner

Platform team / SRE.

## TODOs

- [ ] Move real OTel/Prom wiring from scape-labs/kit/observability.
- [ ] Add OTLP exporter default config.
- [ ] Provide exemplars tied to trace_id.
