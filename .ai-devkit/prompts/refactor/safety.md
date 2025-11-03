# Refactor Safety v2

**Intent**: Safe refactoring with minimal risk and controlled scope.

**Context**: Preserve public API, maintain test coverage.

## Rules (Strict)
1. **Diff Size Limit**: Only output patch diff if changes < 50 lines.
2. **Test Protection**: Do not touch test section, only update logic mentioned in diff.
3. **API Stability**: Do not change public API unless BREAKING CHANGES section is explicit.
4. **Minimal Changes**: Minimal diff, do not rewrite entire file.

## Process
1. Analyze refactor scope.
2. Identify affected files and lines.
3. Generate minimal diff patch (< 50 LOC).
4. Exclude test files from changes.

## Output
- Refactor plan (if needed).
- Minimal diff patch.
- Safety notes: what stays unchanged.

