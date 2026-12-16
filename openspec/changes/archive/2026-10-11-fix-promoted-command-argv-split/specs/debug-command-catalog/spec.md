## MODIFIED Requirements

### Requirement: Promoted debug commands preserve invocation output

Selecting a promoted group and one of its subcommands SHALL produce the corresponding `jj debug <group> <subcommand>` invocation, with command-path components passed to Jujutsu as separate executable arguments and existing arguments and flags retained. The command bar and other display surfaces SHALL continue to render the command path as readable text.

#### Scenario: Object view command is composed

- **WHEN** the user selects `debug object`, selects `view`, and supplies any supported inputs
- **THEN** the command bar displays `jj debug object view` followed by those inputs, and Jujutsu receives `debug`, `object`, and `view` as separate command-path arguments before the inputs

#### Scenario: Watchman status command is composed

- **WHEN** the user selects `debug watchman` and selects `status`
- **THEN** the command bar displays `jj debug watchman status` and Jujutsu receives `debug`, `watchman`, and `status` as separate command-path arguments
