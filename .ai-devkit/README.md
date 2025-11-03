# AI DevKit for Go (Contract-First)

A structured prompt library and workflow system for Cursor AI, optimized for Go projects following Clean Architecture and contract-first development.

## Overview

This DevKit provides:
- **Organized Prompt Library**: Presets categorized by task type (API, test, review, refactor)
- **Context Anchor**: Domain glossary and architecture knowledge
- **Reasoning Mode**: Force AI to explain design before coding
- **Safety Guardrails**: Refactor limits, test protection, API stability
- **Macro Workflows**: Common task sequences

## Structure

```
.ai-devkit/
├── context/
│   └── core.md              # Domain glossary & architecture anchor
├── prompts/
│   ├── api/                # API development presets
│   │   ├── spec.md         # Feature specification
│   │   ├── scaffold.md     # Scaffold Go files
│   │   ├── openapi-sync.md # Sync with OpenAPI contract
│   │   └── service.md      # Service layer implementation
│   ├── test/               # Testing presets
│   │   ├── generate.md     # Test generation
│   │   └── reasoning.md    # Test reasoning mode
│   ├── review/             # Code review presets
│   │   ├── architecture.md # Architecture review
│   │   └── pre-pr.md       # Pre-PR checklist
│   ├── refactor/           # Refactoring presets
│   │   └── safety.md       # Safe refactoring v2
│   └── reasoning-mode.md   # Explain before code
├── rules/
│   ├── cursor-rules.md      # Core Go API rules
│   └── guardrails.md       # Safety & context limits
├── macros.md                # Workflow macros
└── README.md               # This file
```

## Installation

To use this DevKit in multiple projects, see [INSTALL.md](./INSTALL.md).

**Quick install** (if you have the init script):
```bash
./init-devkit.sh /path/to/your-project
```

## Quick Start

### 1. Load Context
Start any feature work by loading the context anchor:
```
Load .ai-devkit/context/core.md
```

### 2. Use Presets
Reference presets by path when asking Cursor AI:
```
Use prompts/api/spec.md to specify the "user-registration" feature
```

### 3. Run Macros
See [macros.md](./macros.md) for workflow sequences like `/feature`, `/selftest`, `/refactor-safe`.

## Core Principles

1. **Contract-First**: OpenAPI is single source of truth
2. **Clean Architecture**: Layer boundaries (router → handler → service → repo)
3. **Minimal Changes**: Diff < 50 LOC for refactors
4. **Test Isolation**: Fake repos, no external I/O
5. **Reasoning Before Code**: Explain design decisions first

## Features

### Prompt Categories
- **API**: Specification, scaffolding, OpenAPI sync, service implementation
- **Test**: Table-driven generation, reasoning mode
- **Review**: Architecture checks, pre-PR validation
- **Refactor**: Safety rules, minimal diffs

### Safety Features
- Refactor limit: < 50 LOC changes
- Test protection: Don't touch tests during refactor
- API stability: No breaking changes unless explicit
- Context anchors: Reset AI understanding with core.md

### Reasoning Mode
Force AI to explain design before coding:
- Layer boundary rationale
- Error mapping decisions
- Architecture alignment
- Potential issues

## Usage Examples

### Feature Development
```markdown
Execute /feature workflow for "blog-post":
1. Load .ai-devkit/context/core.md
2. Run prompts/api/spec.md
3. Run prompts/reasoning-mode.md
4. Run prompts/api/scaffold.md
5. Run prompts/api/service.md
6. Run prompts/test/generate.md
```

### Safe Refactoring
```markdown
Use prompts/refactor/safety.md to refactor [file/scope]
- Ensure changes < 50 LOC
- Do not touch test files
- Preserve public API
```

### Test Generation with Review
```markdown
Execute /selftest workflow:
1. Run prompts/test/reasoning.md
2. Run prompts/test/generate.md
3. Run prompts/review/pre-pr.md
```

## Customization

### Update Domain Glossary
Edit `.ai-devkit/context/core.md` to add project-specific entities and conventions.

### Add Custom Presets
Create new files in appropriate category directories:
- `prompts/api/` for API-related tasks
- `prompts/test/` for testing tasks
- `prompts/review/` for review tasks
- `prompts/refactor/` for refactoring tasks

### Modify Rules
Edit `.ai-devkit/rules/` files to adjust:
- Architecture constraints (`cursor-rules.md`)
- Safety limits (`guardrails.md`)

## Best Practices

1. **Always load context first** for new features
2. **Use reasoning mode** when AI starts making assumptions
3. **Run pre-PR review** before submitting PRs
4. **Keep refactors small** (< 50 LOC)
5. **Sync with OpenAPI** regularly using `prompts/api/openapi-sync.md`

## Tips from Reddit Community

- **Organize prompts by task type** → easier to maintain
- **Reuse context definitions** → smaller context, better performance
- **Explain before coding** → more consistent output
- **Limit refactor scope** → safer changes
- **Self-test workflow** → higher test quality

## Version

**v2.0** - Enhanced with:
- Organized prompt categories
- Context anchor system
- Reasoning mode
- Refactor Safety v2
- Macro workflows
- Optimized prompt style

---

For detailed macro workflows, see [macros.md](./macros.md).

