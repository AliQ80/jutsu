## Context

Jutsu keeps a static, hand-maintained command catalog in `jj_commands.go`. The catalog is the source for the composer, while `tools/gen-descriptions` uses the installed jj CLI to refresh documentation fields without adding or removing catalog entries or changing hand-authored metadata such as interactive markers. The compatibility badge compares the installed jj version with a constant in `main.go`. See proposal.md and `specs/jj-vcs-compatibility/spec.md` for the requested behavior.

## Goals / Non-Goals

**Goals:**

- Make the static catalog complete for the jj 0.44.0 command and option additions.
- Keep generated help text and manually maintained catalog metadata synchronized with jj 0.44.0.
- Route the new interactive absorb modes through the existing TTY handoff path.
- Establish repeatable verification that catches catalog drift and confirms compatibility behavior.

**Non-Goals:**

- Redesigning the command catalog schema or generator.
- Adding support for jj versions newer than 0.44.0 in this change.
- Parsing or adapting jj command output beyond updating the exposed help and options.
- Changing the existing multiplexer or pty handoff implementation.

## Decisions

### Add structural catalog entries manually, then regenerate documentation

Add the new flags and subcommands to the existing catalog structures first, using jj 0.44.0 help as the source for names, aliases, value requirements, and input types. Then run `go run tools/gen-descriptions/main.go` with jj 0.44.0 installed to refresh descriptions and usage metadata.

This is preferred over replacing `jj_commands.go` wholesale because the generator intentionally only rewrites documentation fields and cannot discover the structural entries that Jutsu needs to add. It also preserves Jutsu-specific metadata such as `Interactive`, mandatory flags, and conflict declarations. Stale hand-written comments around tag options must be removed or corrected as part of the catalog update.

### Reuse the existing interactive-invocation contract

Mark `absorb -i`/`--interactive` and `--tool` as interactive catalog options and add focused cases to the existing `isInteractiveInvocation` tests. No new execution path is needed: the current interactive predicate and handoff machinery remain the single route for commands that require a real terminal.

This avoids special-casing absorb in execution code and keeps editor/picker behavior consistent with `split`, `squash`, and other interactive jj commands. The tests must cover the new options as well as a direct absorb invocation to prevent over-classifying the command.

### Treat jj 0.44.0 as the compatibility target, not as a runtime feature gate

Bump the compatibility constant used by the existing version badge and leave version parsing/rendering unchanged. Jutsu will continue to compose commands for the configured catalog; the version indicator communicates exact, same-minor, and mismatched installations rather than blocking execution.

Changing only the target constant is preferred to adding runtime branching because the catalog is versioned as a whole and the requested release is the new compatibility baseline.

### Validate generated metadata and behavior separately

Use the generator against jj 0.44.0 to verify help metadata, then run Go formatting, vetting, unit tests, and build checks. Finally exercise the relevant composer flows and the manual `test-jj` suite with jj 0.44.0. This separates static catalog drift from interactive execution and end-to-end CLI compatibility failures.

## Risks / Trade-offs

- **[Risk]** jj 0.44.0 is not installed where the catalog is edited, so regeneration cannot be completed locally. **→ Mitigation:** make jj 0.44.0 an explicit prerequisite for the implementation/verification task and retain the generator as the source-of-truth check.
- **[Risk]** A structural option may be added with incorrect input or alias metadata even if its description is regenerated. **→ Mitigation:** compare every new entry against `jj util markdown-help` and add catalog-focused assertions for names, aliases, and interactive markers where practical.
- **[Risk]** Marking an absorb option interactive incorrectly could either capture a picker as plain output or unnecessarily suspend/handoff a direct command. **→ Mitigation:** test both interactive options and an ordinary absorb invocation through `isInteractiveInvocation`.
- **[Risk]** jj's changed `file search` output can surprise users relying on the previous default. **→ Mitigation:** expose and document `--name-only`, and make the generated 0.44.0 help text visible in the composer.

## Migration Plan

1. Implement the catalog and compatibility-target updates with jj 0.44.0 available.
2. Regenerate descriptions, run automated checks, and execute the relevant manual suite.
3. Ship the change as the jj 0.44.0 support baseline.
4. If validation reveals an incompatibility, revert the catalog/version change as one unit; no persisted data or external API migration is required.
