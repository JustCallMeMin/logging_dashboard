# Test Reasoning Mode

**Intent**: Explain test strategy and assertions before generating code.

**Context**: Go testing best practices. Test quality over quantity.

## Process
**Step 1 - Reasoning (Required)**:
- Explain: test strategy for [FILE/TYPE].
- Analyze: edge cases, error paths, success scenarios.
- Design decisions: table structure, fake repo design, assertion approach.

**Step 2 - Review**:
- User reviews reasoning output.

**Step 3 - Code Generation**:
- After approval, generate test code following the stated strategy.

## Why This Matters
- Forces AI to think before coding → higher test quality.
- Avoids redundant tests or missing critical paths.
- Particularly useful with contract-first: tests must cover OpenAPI contract.

