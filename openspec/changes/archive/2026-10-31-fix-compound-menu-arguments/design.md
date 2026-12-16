## Context

See proposal.md for the observed failures. `buildInvocation()` already splits catalog command names using `strings.Fields`, but appends the resolved subcommand `Value` (or fallback `Name`) as a single argv element. Seven help entries use values such as `-k revsets`; the backend utility uses the fallback name `backend name`. Execution uses structured argv, so no shell splits these strings later.

## Goals / Non-Goals

**Goals:** Apply a consistent tokenization convention to trusted catalog command syntax while keeping literal user input and readable presentation independent.

**Non-Goals:** Shell parsing, changes to variadic input behavior, trimming user values, or redesigning help-topic navigation.

## Decisions

### Split resolved catalog subcommand syntax at composition time

Use `strings.Fields` on the resolved subcommand execution value, matching the existing treatment of command names. Keep the unsplit string in short and long display parts. Document that subcommand Value/Name syntax is whitespace-separated command tokens, not shell-quoted text.

An explicit token slice in every compound catalog entry would also work, but adds a new representation, cloning concerns, and migration work for eight static choices. Shell parsing would unnecessarily introduce quoting and expansion semantics. Neither is needed for the current catalog, whose compound entries contain only fixed syntax tokens.

### Preserve input handling and execution paths

Do not split flag input values, non-variadic positional inputs, or display strings. All execution backends continue consuming the same structured invocation, so the correction belongs in composition rather than in individual execution paths.

## Risks / Trade-offs

- [Future catalog tokens might need embedded whitespace] → Document the syntax convention; use an explicit argv representation in a future change if such a token is required. User values retain their existing literal representation.
- [A display-only assertion could miss this regression] → Assert exact argv arrays for every affected menu choice, plus readable display strings and preservation of literal inputs.

## Migration Plan

No persisted state or dependency migration is needed. Update composition and regression tests together, run the Go tests and vet, then manually select the help topics and backend utility in Jutsu. Rollback consists of reverting the composition change and its tests.
