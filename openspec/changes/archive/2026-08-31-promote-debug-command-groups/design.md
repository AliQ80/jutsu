## Context

The static catalog represents command groups either as a command whose name contains the parent words, as with `git remote`, or as flattened subcommand names. The command builder already appends the selected command name and selected subcommand name, so promoted groups can use the established catalog representation without changing command composition.

## Goals / Non-Goals

**Goals:**
- Represent `debug object` and `debug watchman` using the same promoted-group pattern as `git remote`.
- Preserve all existing arguments, flags, descriptions, and generated command strings for the moved operations.
- Add focused regression coverage for catalog shape and representative composed commands.

**Non-Goals:**
- Changing `jj` command semantics or adding new debug operations.
- Refactoring the catalog data model or command-building logic.
- Changing pane layout, navigation mechanics, or unrelated command groups.

## Decisions

- **Use promoted command names.** Add `debug object` and `debug watchman` as peer `Command` entries under the Tools category. This matches the existing `git remote` approach and requires no special-case builder logic.
- **Move, do not duplicate, operation definitions.** Transfer the six object and four Watchman entries into the corresponding promoted command's `SubCmds` list. This avoids duplicate catalog entries and prevents ambiguous navigation.
- **Retain operation metadata unchanged.** Preserve each moved entry's `Name`, descriptions, arguments, flags, input types, and required-input behavior. Only the parent location changes.
- **Test both shape and output.** Extend the debug catalog test to assert the two promoted commands and their child names, and add representative command-builder assertions like the existing promoted Git-group test.

## Risks / Trade-offs

- **[Risk] Existing tests or helpers may assume every debug operation is a direct subcommand.** → Update those expectations to distinguish the two promoted groups from the remaining direct debug entries.
- **[Risk] A moved entry could lose metadata during manual relocation.** → Keep the entry bodies intact and verify representative arguments/flags in catalog tests.

## Migration Plan

No runtime or persisted-data migration is required. Apply the catalog and test changes together; rollback is deleting the two promoted command entries and restoring the original flattened entries.
