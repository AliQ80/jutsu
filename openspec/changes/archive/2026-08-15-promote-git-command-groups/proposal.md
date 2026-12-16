## Why

Jutsu currently flattens `jj git remote ...` and `jj git colocation ...` into subcommand names under `git`, which diverges from jj's actual command hierarchy and makes related command groups harder to discover. Promoting these groups to first-class commands will mirror the jj 0.44.0 help tree while preserving the generated invocations.

## What Changes

- Add a `git remote` command under Sync containing `list`, `add`, `remove`, `rename`, and `set-url`.
- Add a `git colocation` command under Setup containing `enable`, `disable`, and `status`.
- Keep the existing `git` commands for fetch/push/import/export and clone/init/root in their current categories.
- Update catalog tests and command-navigation expectations to validate the new hierarchy and generated command strings.
- Preserve the existing handling for other flattened nested command names that are outside this change.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `jj-vcs-compatibility`: Keep the command composer hierarchy aligned with jj 0.44.0 by exposing `git remote` and `git colocation` as command groups rather than flattened subcommands.

## Impact

- `jj_commands.go` static command catalog and generated descriptions.
- `tools/gen-descriptions/main.go` validation/generation paths may need updated coverage for command names containing spaces.
- Catalog tests that locate and focus Git commands.
- No jj CLI behavior, runtime dependencies, or external APIs change.
