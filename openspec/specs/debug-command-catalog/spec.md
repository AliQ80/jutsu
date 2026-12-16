# debug-command-catalog Specification

## Purpose

Keep grouped `jj debug` operations discoverable as command-level groups while preserving the exact executable commands produced by the composer.

## Requirements

### Requirement: Debug groups are command-pane entries
The command catalog SHALL expose `debug object` and `debug watchman` as selectable command-pane entries under Tools.

#### Scenario: Object group is selectable
- **WHEN** the user selects the `debug object` command
- **THEN** the subcommand pane lists `commit`, `file`, `operation`, `symlink`, `tree`, and `view`

#### Scenario: Watchman group is selectable
- **WHEN** the user selects the `debug watchman` command
- **THEN** the subcommand pane lists `status`, `query-clock`, `query-changed-files`, and `reset-clock`

### Requirement: Promoted debug commands preserve invocation output
Selecting a promoted group and one of its subcommands SHALL produce the corresponding `jj debug <group> <subcommand>` invocation, with each command-path component passed as a separate executable argument and the existing arguments and flags retained. The command bar SHALL display the command path as readable text.

#### Scenario: Object view command is composed
- **WHEN** the user selects `debug object`, selects `view`, and supplies any supported inputs
- **THEN** the command bar displays `jj debug object view` followed by those inputs, and execution passes `debug`, `object`, and `view` as separate command-path arguments before the inputs

#### Scenario: Watchman status command is composed
- **WHEN** the user selects `debug watchman` and selects `status`
- **THEN** the command bar displays `jj debug watchman status`, and execution passes `debug`, `watchman`, and `status` as separate command-path arguments

### Requirement: Flattened debug entries are removed
The catalog SHALL NOT expose `object <subcommand>` or `watchman <subcommand>` as direct subcommand labels beneath a single `debug` command.

#### Scenario: Debug subcommand list uses grouped entries
- **WHEN** the user selects the `debug` command
- **THEN** its direct subcommand list contains neither `object commit` nor `watchman status`-style flattened entries
