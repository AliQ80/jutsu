## Context

See proposal.md for motivation and specs/jj-vcs-compatibility/spec.md for the user-visible contract. The command catalog is static metadata; the description generator updates existing entries only, so newly introduced command paths need explicit catalog entries. Interactive detection is separate from command metadata and must account for converge's mode-dependent behavior.

## Goals / Non-Goals

**Goals:** Keep the catalog, supported-version metadata, help text, and tests in sync with the documented jj 0.46.0 CLI.

**Non-Goals:** Implement repeatable `git push --remote` input or expose converge's hidden completion-only `-i`; change general command-composition behavior or add dependencies.

## Decisions

- Use the installed jj 0.46.0 CLI as the concrete source of truth for new command paths, argument ordering, and flags: check `jj --help`, `jj util markdown-help`, and the saved 0.46.0 Bash completion. Release notes guide behavior-description updates; do not treat completion-only entries as user-facing options.
- Add only the missing catalog entries manually, then run `tools/gen-descriptions/main.go` to refresh prose for existing entries. This preserves the generator's narrow rewrite behavior and avoids hand-maintaining descriptions it can derive.
- Represent choice groups and positional arguments using existing catalog conventions. Keep converge's default interactive marker/predicate aligned with `--no-interactive`, and route `file edit` through the established TTY handoff rather than adding a new execution path.
- Replace version-specific compatibility coverage with 0.46.0 assertions while retaining tests for behavior whose existing contract still applies. Verify command composition, required inputs, interaction routing, and the compatibility indicator.

## Risks / Trade-offs

- [CLI help, completion, and release notes may differ in coverage] → Cross-check each new option and positional argument against installed `jj` help; document only confirmed behavior.
- [A broad catalog audit may uncover unrelated drift] → Keep this change limited to the requested 0.46.0 items and report audit findings separately rather than silently expanding scope.
- [Workspace removal is destructive] → Preserve the workspace name in the composed command and make clear that removing that named workspace deletes its corresponding directory.

## Migration Plan

No data migration is required. Update the catalog and compatibility target together; validate the spec-driven change and run the assigned Go checks. Rollback consists of reverting these catalog/version/test changes as a unit.
