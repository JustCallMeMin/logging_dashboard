# Context Anchor - Domain & Architecture

## Architecture Context
- **Codebase**: Go, Clean Architecture
- **Approach**: Contract-first (OpenAPI is single source of truth)
- **Layer Order**: router → handler → service → repo (interface)
- **No DB calls from handler** - all I/O via repo interface

## Domain Glossary
Common entities and their invariants (update per project):

### Core Entities
- **LogEntry**: Log entry with timestamp, level, service, message, metadata
- **Service**: Microservice identifier and metadata
- **LogStream**: Real-time log stream connection via WebSocket
- **Repo**: Repository pattern interface (no concrete DB implementation in service layer)

### Key Conventions
- `context.Context` as first parameter in all public methods
- Sentinel errors: `ErrNotFound`, `ErrConflict`, `ErrValidation`
- Error wrapping: `fmt.Errorf("%w", err)`
- HTTP mapping: 400/401/403/404/409/422/500
- JSON error shape: `{error: {code, message}}`

## Constraints
- **No global mutable state**
- **Contract-first**: Fix code to match OpenAPI, not vice versa
- **Test isolation**: Fake repo, no external I/O in unit tests
- **Refactor limit**: Changes < 50 LOC, preserve public API

---
*Load this context at the start of any macro/preset to reset AI understanding*

