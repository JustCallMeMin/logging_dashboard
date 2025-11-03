# Explain Before Code (Reasoning Mode)

**Intent**: Force AI to explain design decisions before coding to improve consistency.

**Context**: Go, Clean Architecture, Contract-first. Prevent AI from making assumptions.

## Process

### Step 1: Reasoning (Required)
Before generating code, explain:

1. **Design Decisions**:
   - Layer boundaries: why is logic in service not in handler?
   - Error mapping: HTTP status codes rationale (422 vs 400 vs 409).
   - Struct naming: why this name, snake_case vs camelCase?
   - Data flow: request → handler → service → repo → response.

2. **Architecture Alignment**:
   - How does this code follow Clean Architecture?
   - Contract-first: where is this schema from in OpenAPI?

3. **Potential Issues**:
   - Edge cases to handle.
   - Error scenarios.
   - Thread safety concerns.

### Step 2: User Review
- User reviews reasoning output.
- Approve or request clarification.

### Step 3: Code Generation
- After approval, generate code following the stated reasoning.

## Why This Matters
- Forces AI to think before coding → fewer logic and design errors.
- Particularly useful when AI starts "inventing structs" or jumping logic.
- With contract-first: ensures AI understands OpenAPI before implementing.

---

**Use Case**: Use when AI starts jumping logic or inventing types/schemas.

