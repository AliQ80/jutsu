## Context

See proposal.md for the failure description. The command catalog stores promoted nested jj paths such as `git remote` as a single display-oriented command name, while execution consumes a literal `[]string` argv. The existing direct, TTY, and multiplexer handoffs all use that argv, so the correction belongs at composition rather than in individual execution paths.

## Goals / Non-Goals

**Goals:**
- Keep display text and executable argv as distinct representations.
- Emit multi-token command paths as separate argv elements without changing argument/flag handling or the formatting shown to users.
- Cover all promoted groups with spaces in their catalog names.

**Non-Goals:**
- Change command catalog organization or user-facing labels.
- Parse or split user-provided argument and flag values; those must remain literal.
- Add special cases to normal, interactive, or multiplexer execution code.

## Decisions

- Split only the catalog command path when adding it to executable argv. Keep the original command name intact in short/long display forms. This fixes the semantic boundary where catalog path labels become CLI tokens while preserving presentation and literal-value guarantees.
- Use the same composed argv for all execution handoffs. Fixing composition once avoids divergent behavior between captured-output, TTY, and multiplexer execution.
- Add regression assertions on `jjInvocation.argv` for representative Git and debug promoted groups, alongside checks that display strings and arguments remain unchanged. This catches the failure that display-only tests missed.
- Use whitespace tokenization for catalog command paths rather than introducing a new path field or command model. The catalog's space-separated names already represent CLI path components; a separate representation would widen the change without improving this fix.

## Risks / Trade-offs

- [A catalog command name could contain intentional whitespace within one CLI token] → Limit token splitting to the command path; positional and flag values remain single literal argv elements, and current space-containing catalog names represent nested jj paths.
- [A correction to argv could alter display formatting if both forms share the split result] → Preserve separate display assembly from the original command name and assert the expected display strings in regression tests.

## Migration Plan

No migration is required. The change affects only the argv generated for promoted multi-token command groups. Rollback is reverting the composition change and its tests.
