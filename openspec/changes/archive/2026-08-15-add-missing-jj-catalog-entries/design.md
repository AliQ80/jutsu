## Context

The catalog in `jj_commands.go` is hand-authored command metadata, while `jj-zsh.sh` captures the supported jj CLI completion surface. The comparison identified missing command trees and options as well as aliases and one naming mismatch. See `proposal.md` and the compatibility delta for the required behavior.

## Goals / Non-Goals

**Goals:**
- Make the catalog match the checked-in completion surface for commands, subcommands, flags, and supported aliases.
- Retain existing metadata conventions for arguments, input requirements, conflicts, and interactive commands.
- Add focused regression coverage for the newly represented catalog paths and option forms.

**Non-Goals:**
- Change the composer UI, command construction model, or global flag handling.
- Support jj features not present in the checked-in completion definition.
- Automatically parse the completion script at runtime.

## Decisions

### Treat `jj-zsh.sh` as the comparison source

Add only entries represented by the checked-in completion file, preserving its canonical command paths and option spellings. This keeps the requested update bounded to an available versioned reference rather than guessing against an installed jj version.

Alternative considered: querying the local `jj --help` output. Rejected because it may describe a different installed version and would not be reproducible from the repository alone.

### Extend the existing static metadata model

Represent command trees, flags, input requirements, conflicts, and interactive markers through the existing `Command`, `SubCommand`, `Flag`, and `Arg` fields. Extend `Flag` with alternate spellings while retaining `Value` as the primary execution spelling. The command builder SHALL always emit `Value`; alternate spellings are documentation-only metadata displayed as accepted equivalents. Use the first short spelling from jj completion data as `Value` when available, otherwise use the canonical long spelling; subsequent short and long forms become alternate spellings. Use catalog structures already established for nested Git and debug-style commands.

Alternative considered: adding a completion-script parser or a second metadata source. Rejected because it duplicates the catalog's rendering and execution metadata needs and expands runtime complexity.

### Verify catalog surface with focused tests

Add or extend catalog tests to assert newly added command paths, primary execution spellings, alternate displayed aliases, and the corrected `log --revision` spelling. Retain the full Go test suite as final verification.

Alternative considered: relying only on manual visual inspection. Rejected because the catalog is large and easy to regress during future updates.

## Risks / Trade-offs

- [Completion data may contain deprecated or unusable options] → Preserve documented completion entries, but use their completion descriptions and existing catalog conventions to mark deprecated options accurately where relevant.
- [Large static catalog update introduces malformed nested paths or aliases] → Validate representative construction paths through focused tests and run `go test ./...`.
- [Interactive options may be added without terminal handoff metadata] → Audit all new editor, tool, and interactive options against the existing interactive-invocation rules before completing the update.

## Migration Plan

The catalog change is additive and ships with the normal binary release. No data migration or rollback procedure is needed; reverting the catalog commit restores the prior command surface.
