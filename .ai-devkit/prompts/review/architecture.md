# Architecture & Code Review

**Intent**: Review code quality, architecture adherence, and safety concerns.

**Context**: Go, Clean Architecture, Contract-first principles.

## Review Areas
1. **Architecture**: Layer boundaries (router → handler → service → repo).
2. **Clean Code**: Context usage, error handling, naming conventions.
3. **Thread Safety**: No global mutable state, context deadline/timeout.
4. **Contract Alignment**: Code matches OpenAPI contract.

## Output
- Issues found with severity (critical/warning/suggestion).
- Minimal diff patches to fix issues.
- Do not refactor entire file, only fix problematic parts.

