# Test Generation (Table-Driven)

**Intent**: Generate table-driven unit tests with isolated, deterministic assertions.

**Context**: Go testing conventions. No external I/O, use fake repo.

## Target
Generate table-driven tests for [FILE/TYPE].

## Structure
- Table-driven format with test cases.
- Fake repo in-memory (no DB, no network).
- Test cases derived from Gherkin acceptance criteria.
- Assertions: JSON response shape, HTTP status codes, error codes.

## Constraints
- No external I/O (file, network, DB).
- Fake repo in-memory for isolation.
- Cover success paths and main error branches.

