# Feature Specification (Contract-First)

**CONTRACT-FIRST SPECIFICATION FOR**: <FEATURE>.

**Context Anchor**: Load `.ai-devkit/context/core.md` before proceeding.

## Output Structure
1. **Goal**: Feature objectives, role in system, processing flow.
2. **OpenAPI Snippet**: path/method, request/response schemas, status codes, examples.
3. **Entities + Invariants**: Domain entities and business rules.
4. **Acceptance Criteria**: Gherkin format (Given/When/Then).
5. **Non-functional**: idempotency, latency, auth, rate limit.

## Constraints
- If information is missing, add `TODO_<KEY>` instead of guessing.
- OpenAPI is the single source of truth.
- Do not invent schemas if not present in spec.

