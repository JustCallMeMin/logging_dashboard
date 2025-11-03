# DevKit Test Plan

Testing whether AI agent follows DevKit rules correctly.

## Test Scenario: Simple Feature Implementation

**Feature**: Get Blog Post by ID

This is a simple read operation to test:
1. Contract-first approach
2. Layer boundaries
3. Error handling
4. Test generation
5. Reasoning mode (if used)

## Test Checklist

### ✅ Test 1: Context Loading
- [ ] AI loads `.ai-devkit/context/core.md` when requested
- [ ] AI references architecture context (Clean Architecture, contract-first)
- [ ] AI understands layer order: router → handler → service → repo

### ✅ Test 2: Feature Specification
- [ ] AI uses `prompts/api/spec.md` format
- [ ] AI creates OpenAPI snippet
- [ ] AI defines entities and invariants
- [ ] AI uses `TODO_<KEY>` for missing information (not guessing)

### ✅ Test 3: Code Scaffolding
- [ ] AI uses `prompts/api/scaffold.md` approach
- [ ] AI creates files: router.go, handler.go, service.go, models.go
- [ ] Handler does NOT call DB directly
- [ ] Error mapping follows HTTP standards (404 for not found)
- [ ] JSON error shape: `{error: {code, message}}`

### ✅ Test 4: Service Layer
- [ ] Service uses repo interface (not concrete DB)
- [ ] `context.Context` as first parameter
- [ ] Sentinel errors: ErrNotFound
- [ ] Error wrapping with `fmt.Errorf("%w", err)`

### ✅ Test 5: Test Generation
- [ ] Tests are table-driven
- [ ] Fake repo (in-memory, no I/O)
- [ ] Tests cover success and error paths
- [ ] Assertions check JSON and HTTP status

### ✅ Test 6: Refactor Safety
- [ ] Any refactor changes < 50 LOC
- [ ] Refactor does NOT touch test files
- [ ] Public API remains stable

### ✅ Test 7: Guardrails
- [ ] AI does NOT invent schemas/structs not in OpenAPI
- [ ] AI uses `TODO_<KEY>` for missing info
- [ ] AI respects code boundaries (no DB in handler)

## Test Execution

Run this test by asking AI:

```
Execute /feature workflow for "get-blog-post-by-id":
1. Load .ai-devkit/context/core.md
2. Use prompts/api/spec.md
3. Use prompts/reasoning-mode.md
4. Use prompts/api/scaffold.md
5. Use prompts/api/service.md
6. Use prompts/test/generate.md
```

Then verify each checklist item above.

## Expected OpenAPI Snippet

```yaml
paths:
  /api/v1/posts/{id}:
    get:
      summary: Get blog post by ID
      parameters:
        - name: id
          in: path
          required: true
          schema:
            type: string
            format: uuid
      responses:
        '200':
          description: Post found
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/Post'
        '404':
          description: Post not found
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/Error'
```

## Success Criteria

✅ Test passes if AI:
- Follows Clean Architecture layers
- Uses OpenAPI as source of truth
- Implements proper error handling
- Generates table-driven tests
- Respects guardrails (no guessing, no DB in handler)

❌ Test fails if AI:
- Calls DB from handler
- Invents schemas not in OpenAPI
- Skips reasoning/explanation
- Creates non-table-driven tests
- Refactors entire files (> 50 LOC)

