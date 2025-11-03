# Guardrails & Safety Rules

## Missing Information
- Missing information → insert `TODO_<KEY>` instead of guessing.
- Do not invent structs, schemas, or APIs if not present in spec/OpenAPI.

## Refactor Safety v2
- **Only output patch diff if changes < 50 lines.**
- **Do not touch test section**, only update logic mentioned in diff.
- Do not change public API unless BREAKING CHANGES section is explicit.
- All proposals must be minimal diff, do not rewrite entire file if not needed.

## Context Limits
- AI loses context after ~2K tokens. Always anchor with file header and goals.
- When context is long, remind: current module, codebase style (Go/Clean), contract-first.

## Code Boundaries
- Handler must not call DB directly.
- Service does not depend on concrete DB, only uses repo interface.
- Tests have no external I/O, use fake repo in-memory.
