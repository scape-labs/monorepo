# protos/

Shared `.proto` files for the platform. Services depend on these definitions
to publish/consume platform-level events and data.

## Layout

| Path                  | Contents                                            |
| --------------------- | --------------------------------------------------- |
| `payments/v1/`        | PaymentEvent, Refund                                |
| `ledger/v1/`          | Posting, BalanceDefinition                          |
| `common/v1/`          | Money, Pagination                                   |
| `auth/v1/`            | Identity                                            |
| `observability/v1/`   | Event (warehouse event envelope)                    |

## Owner

Platform team / per-domain owners (payments, ledger, auth, observability).

## TODOs

- [ ] Move real proto files from per-service repos.
- [ ] Wire `buf generate` via `.github/workflows/ci.yml`.
- [ ] Publish generated Go code to a `protos-go` module so services can
      consume it without re-running buf.
