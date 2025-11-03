# Go API Rules (Clean Architecture)
- Layer: router → handler → service → repo interface. Handler must not call DB.
- context.Context always first parameter of public methods.
- Error: sentinel errors (ErrNotFound/ErrConflict/ErrValidation). Wrap with `fmt.Errorf("%w", err)`.
- HTTP: error mapping → 400/401/403/404/409/422/500 standard; JSON has `error.code` and `error.message`.
- Contract-first: `openapi.yaml` is single source of truth. Mismatch → prioritize fixing code to match contract.
- Test: table-driven, fake repo, no external I/O.
- Concurrency: avoid global mutable state; deadline/timeout via context.
