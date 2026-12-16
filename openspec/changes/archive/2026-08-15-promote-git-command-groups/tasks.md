## 1. Reshape the command catalog

- [x] 1.1 Move the `remote` leaf operations from Sync's flattened `git` subcommands into a first-class `git remote` command with `list`, `add`, `remove`, `rename`, and `set-url` subcommands, preserving their arguments, flags, and descriptions.
- [x] 1.2 Move the `colocation` leaf operations from Setup's flattened `git` subcommands into a first-class `git colocation` command with `enable`, `disable`, and `status` subcommands, preserving their metadata.
- [x] 1.3 Confirm the existing command-name and description-generation paths handle spaced command names; update only generator comments or logic required for the new catalog shape, while retaining fallback support for other flattened groups.
- [x] 1.4 Regenerate command descriptions and verify the resulting catalog still places Sync and Setup commands in their intended categories.

## 2. Update regression coverage

- [x] 2.1 Update catalog placement tests to assert `git remote` and `git colocation` are commands with the expected leaf subcommands, while `git` retains only its non-grouped operations in each category.
- [x] 2.2 Update flag and focus helpers/tests to navigate to `git remote` directly and verify the existing `add` and `set-url` input flags remain available and required where applicable.
- [x] 2.3 Add command-construction assertions for representative invocations including `jj git remote add` and `jj git colocation enable`, proving the promoted group names are emitted exactly once.

## 3. Validate the change

- [x] 3.1 Format the changed Go files and run the complete Go test suite with `go test ./...`.
- [x] 3.2 Review the final diff for unintended catalog changes, especially unrelated flattened nested commands and generated descriptions.
