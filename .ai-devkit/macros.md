# AI DevKit Macros & Workflows

Macro workflows to combine multiple presets for common tasks.

## `/feature`

Full feature development workflow (contract-first).

**Steps**:
1. Load context: `.ai-devkit/context/core.md`
2. Preset: `prompts/api/spec.md` - Feature specification
3. Preset: `prompts/api/openapi-sync.md` - Ensure OpenAPI exists
4. Preset: `prompts/reasoning-mode.md` - Explain design before code
5. Preset: `prompts/api/scaffold.md` - Generate Go files
6. Preset: `prompts/api/service.md` - Complete service layer
7. Preset: `prompts/test/generate.md` - Generate tests

**Usage**: `/feature <feature-name>`

---

## `/selftest`

Test generation + quality review workflow.

**Steps**:
1. Preset: `prompts/test/reasoning.md` - Explain test strategy
2. Preset: `prompts/test/generate.md` - Generate table-driven tests
3. Preset: `prompts/review/pre-pr.md` - Review test quality

**Usage**: `/selftest <file-or-type>`

**Goal**: Generate high-quality tests with AI self-review, no CI tool needed.

---

## `/refactor-safe`

Safe refactoring with strict guardrails.

**Steps**:
1. Load guardrails: `.ai-devkit/rules/guardrails.md`
2. Preset: `prompts/refactor/safety.md` - Apply Refactor Safety v2
3. Preset: `prompts/review/architecture.md` - Architecture review

**Usage**: `/refactor-safe <scope>`

---

## `/review-pr`

Pre-PR review checklist.

**Steps**:
1. Preset: `prompts/review/pre-pr.md` - PR readiness
2. Preset: `prompts/review/architecture.md` - Architecture check

**Usage**: `/review-pr`

---

## Macro Usage in Cursor

Cursor may not support macro system directly, but you can:

1. **Manual Workflow**: Run each preset in order.
2. **Chat Prompt**: Copy macro steps into chat and request AI to follow sequence.
3. **Custom Command**: Create snippet to paste into Cursor chat.

**Example Chat Prompt**:
```
Execute /feature workflow for "user-registration":
1. Load .ai-devkit/context/core.md
2. Run prompts/api/spec.md
3. Run prompts/reasoning-mode.md
4. ... (continue steps)
```

