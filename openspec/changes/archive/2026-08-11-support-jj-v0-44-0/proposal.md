## Why

Jutsu's command catalog and compatibility indicator currently target jj 0.43.0, so users running jj 0.44.0 cannot discover the release's new commands and flags through the composer and may receive stale help text. Updating the catalog now keeps Jutsu aligned with the current jj CLI, including changes to tag fetching and file-search output.

## What Changes

- Bump Jutsu's supported/expected jj version from 0.43.0 to 0.44.0.
- Add the jj 0.44.0 command surface to the composer:
  - `git clone --tag`.
  - `git push --allow-conflicts`.
  - `file search --name-only` and `-n`/`--line-number`.
  - `run --passthrough`, `--ignore-changes`, and `--ignore-errors`.
  - `absorb -i`/`--interactive` and `--tool`.
  - `tag track` and `tag untrack`.
- Refresh command, subcommand, argument, and flag descriptions from jj 0.44.0, including the changed tag-fetching, tag-pushing, file-search, and revision-run behavior.
- Preserve TTY handoff semantics for the new interactive absorb options and extend the interactive-invocation tests accordingly.
- **BREAKING** Reflect jj 0.44.0's changed `file search` default output and removed `git clone --fetch-tags` behavior, exposing `--name-only` and `--tag` as the corresponding supported choices.
- Verify the catalog, generated descriptions, unit tests, build checks, and the manual jj integration suite against jj 0.44.0.

## Capabilities

### New Capabilities

- `jj-vcs-compatibility`: Maintain Jutsu's supported jj version and expose the jj 0.44.0 command, flag, subcommand, help-text, and interactive-command behavior through the composer.

### Modified Capabilities

None.

## Impact

- `main.go` version compatibility constant and the jj command catalog in `jj_commands.go`.
- `tools/gen-descriptions/main.go` workflow usage and generated command descriptions.
- Interactive invocation tests and any catalog-focused tests needed for the new entries.
- The jj 0.44.0 executable is required for regeneration and manual validation; no new runtime library dependency or public API is introduced.
