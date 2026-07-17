# kit/auth

Authentication (`authn`) and authorisation (`authz`) primitives:

- `authn.Middleware` validates a Bearer JWT or API key from headers.
- `authz.Enforcer` is a thin wrapper around Casbin for policy-based checks.

## Skill

Implements the **service-auth** skill.

## Owner

Platform team / Identity squad.

## TODOs

- [ ] Move real JWT/API-key parsing from scape-labs/kit/auth.
- [ ] Add JWKS-based key rotation.
- [ ] Document the policy model used by `Enforcer`.
