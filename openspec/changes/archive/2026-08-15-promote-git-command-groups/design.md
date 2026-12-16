## Context

The command catalog stores a command's complete executable path in `Command.Name` and appends an optional `SubCommand` name when building the invocation. The current catalog instead stores `remote list`-style and `colocation enable`-style names as flattened subcommands under separate `git` commands. The jj 0.44.0 CLI exposes `git remote` and `git colocation` as command groups, and the composer already permits command names containing spaces.

## Goals / Non-Goals

**Goals:**

- Represent `git remote` and `git colocation` as first-class catalog commands in their existing Sync and Setup categories.
- Preserve the current command execution strings, argument metadata, flag metadata, descriptions, and category placement for the leaf operations.
- Make catalog tests prove both the hierarchy and the resulting `jj` command strings.

**Non-Goals:**

- Redesigning the category or pane navigation model.
- Normalizing every other flattened nested command in the catalog.
- Changing jj compatibility versions, aliases, runtime execution, or the jj CLI itself.

## Decisions

### Use spaced `Command.Name` values for command groups

The catalog will add commands named `git remote` and `git colocation`, with leaf names such as `list`, `set-url`, and `enable` in their `SubCmds` slices. This uses the existing command builder, documentation path construction, and focus/navigation behavior instead of introducing a second hierarchy type.

**Alternative considered:** Keep flattened subcommand names and only change their display labels. Rejected because it would preserve the structural mismatch and make command-group discovery and tests misleading.

### Keep the two existing category placements

`git remote` remains under Sync and `git colocation` remains under Setup. The existing Setup `git` command retains `clone`, `init`, and `root`; the existing Sync `git` command retains `fetch`, `push`, `import`, and `export`.

**Alternative considered:** Merge all Git-related commands into one category or one root command. Rejected because it would erase the current setup/sync organization and create duplicate or ambiguous navigation.

### Preserve compatibility handling for other flattened groups

The description generator's fallback for flattened names such as `debug watchman status` remains in place. Only the two requested Git groups are reshaped; unrelated catalog entries are not opportunistically migrated.

**Alternative considered:** Remove all flattening support and convert every nested group in one change. Rejected as unnecessary scope and a larger compatibility risk.

### Validate through catalog shape and command construction tests

Tests will locate the new command names directly, verify their leaf subcommands, and assert representative built command strings. Existing flag assertions will focus on the new command group names rather than relying on flattened subcommand names.

## Risks / Trade-offs

- **[Risk]** A command name containing spaces could be mishandled by generation or display code. → **Mitigation:** regenerate descriptions from jj help and test both docs/metadata loading and built strings for the new command groups.
- **[Risk]** Existing tests or callers may assume all Git operations are under the `git` command. → **Mitigation:** update catalog lookup expectations and retain the existing `git` entries for their non-grouped operations.
- **[Trade-off]** Other flattened nested commands remain inconsistent. → **Mitigation:** explicitly keep their compatibility path and scope a broader normalization separately if desired.

## Migration Plan

No runtime migration is required. Update the static catalog and its tests, regenerate descriptions if needed, then run the normal Go formatting and test commands. Rollback is a catalog-only revert if the generated metadata or navigation behavior is incorrect.
