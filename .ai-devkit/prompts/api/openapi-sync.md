# OpenAPI Contract Sync

**Intent**: Align Go code with OpenAPI contract without changing business semantics.

**Context**: Contract-first. OpenAPI is single source of truth.

## Process
1. Compare current Go code with `openapi.yaml`: paths, params, status codes, schemas.
2. Identify mismatches (missing fields, wrong types, incorrect status codes).
3. Generate minimal patch to sync code → contract.

## Rules
- Fix code to match contract, not vice versa.
- Preserve business logic semantics.
- Only fix mismatched parts, do not refactor entire file.

