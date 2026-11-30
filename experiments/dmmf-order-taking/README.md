# dmmf-order-taking

A small but complete DMMF-style "OrderTaking" bounded context, written to
verify TODO DMMF-1: can `.gomi` visibility, `@extern`/`@method` modifiers,
JSON DTOs, and a panic-capture adapter carry a real domain model?

- `domain/` — validated value types (abstract via `.gomi`, smart
  constructors only), staged order records
  (`UnvalidatedOrder` → `ValidatedOrder` → `PricedOrder`), closed
  `ValidationError`/`PlaceOrderError`/`PlaceOrderEvent` sums.
- `workflow/` — `validate_order` (fail-fast, injected dependencies),
  `price_order`, `create_events`, `place_order`; panicking dependencies are
  captured by an `@extern` `protect` backed by `shim.go`.
- `adapter/` — hand-written Go `Protect[T](func() T) (T, error)`
  (recover → error).
- `api/` — DTO records with `json` tags, `Service` record with an
  `@method PlaceOrder` returning `(T, error)` to Go callers, `Failure`
  record implementing `error` via `@method`, hand-written tagged-union
  event DTO conversion.

Build and test:

```sh
gom build domain workflow api   # emits .go next to each .gom
go test ./...
```

Provenance: produced by the arm-C subagent in the DMMF-1 clean-environment
experiment (gom-agent-guide + idiomatic-gom, no repo access); see
[docs/sketch/2026-11-30-dmmf-1-ordertaking-experiment.md](../../docs/sketch/2026-11-30-dmmf-1-ordertaking-experiment.md)
and issue #401 for the full record.
