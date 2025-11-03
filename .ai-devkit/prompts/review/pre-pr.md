# Pre-PR Review (Go)

**Intent**: Final review before PR submission.

**Context**: Go codebase standards, PR readiness checklist.

## Checklist
- [ ] All tests pass: `go test ./...`
- [ ] No linter errors: `golangci-lint run`
- [ ] Contract alignment: code matches OpenAPI
- [ ] Error handling: proper error wrapping, HTTP mapping
- [ ] Context usage: `context.Context` as first param
- [ ] No breaking changes to public API
- [ ] Documentation: comments where needed (minimal per rules)

## Output
- Pass/fail with reason.
- If fail, identify issues that must be fixed before PR.

