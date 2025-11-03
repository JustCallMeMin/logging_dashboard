# Service Layer Implementation

**Intent**: Complete service layer with business rules, invariants, and repo interface definition.

**Context**: Clean Architecture. Service depends on repo interface, not concrete DB.

## Output
- Business rules and invariants in service methods.
- Repo interface definition (pure Go, no DB dependencies).
- Standard errors: `ErrNotFound`, `ErrConflict`, `ErrValidation`.

## Constraints
- No concrete DB dependencies in service layer.
- Repo interface simple, pure Go types.
- Error wrapping: `fmt.Errorf("%w", err)`.
- `context.Context` as first parameter of all public methods.

