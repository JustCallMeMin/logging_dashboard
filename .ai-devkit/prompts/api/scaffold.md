# Scaffold Go Layer Files

**Intent**: Implement HTTP layer respecting OpenAPI contract and service API boundaries.

**Context**: Go, Clean Architecture, Contract-first. Don't touch repo layer.

## Files to Generate
- `router.go`: Route registration
- `handler.go`: HTTP handler, validation, error mapping
- `service.go`: Business logic interface (if not exists)
- `models.go`: Request/response models from OpenAPI schema

## Constraints
- Handler validate input, mapping errors to HTTP status (400/401/403/404/409/422/500).
- JSON deterministic, error shape: `{error: {code, message}}`.
- No SQL/DB calls in handler.
- Follow layer boundaries: handler → service → repo interface.

