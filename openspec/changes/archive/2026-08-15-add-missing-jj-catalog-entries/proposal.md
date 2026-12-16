## Why

Jutsu's static command catalog falls behind the jj CLI completion data, hiding supported commands and options from the composer and leaving some option spellings inaccurate. The checked-in `jj-zsh.sh` completion file provides a concrete source for bringing the catalog back into alignment.

## What Changes

- Add completion-defined jj command trees that are absent from the composer catalog, including `bench`, `debug`, Git colocation operations, `git remote set-url`, `git root`, and `version`.
- Add missing command options and supported short aliases to existing catalog entries.
- Correct catalog option spelling where the completion definition identifies a mismatch.
- Preserve Jutsu metadata needed to compose arguments, show help, enforce conflicts, and select interactive terminal handoff where applicable.

## Capabilities

### New Capabilities

- None.

### Modified Capabilities

- `jj-vcs-compatibility`: The composer command surface will cover the checked-in jj completion definitions for commands, subcommands, and flags that are currently absent or mismatched.

## Impact

- `jj_commands.go` command, subcommand, and flag metadata.
- Potential catalog-focused tests and generated descriptions, if regeneration is needed to retain jj help text.
- No new dependencies or external APIs.
