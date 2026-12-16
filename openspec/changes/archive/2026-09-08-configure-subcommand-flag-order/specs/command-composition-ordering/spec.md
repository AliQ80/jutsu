## Purpose

Allow command composition to express subcommand-specific syntax ordering while preserving the current presentation for commands that do not opt into a different order.

## ADDED Requirements

### Requirement: Subcommands can place selected flags before positional arguments

The command composer SHALL support a per-subcommand ordering preference that places selected flags and their input values before populated positional arguments when enabled.

#### Scenario: Config set displays scope before name and value

- **WHEN** the user selects `config set`, selects one scope flag such as `--user`, and supplies `NAME` and `VALUE`
- **THEN** the command bar SHALL display the selected flag before the positional arguments, for example `jj config set --user my.option true`

#### Scenario: Other subcommands retain existing ordering by default

- **WHEN** the user composes a subcommand without the flags-before-arguments preference
- **THEN** the command bar SHALL continue to display populated positional arguments before selected flags and their input values

#### Scenario: Flag input values remain attached to their flags

- **WHEN** a selected flag requires an input value and flags-before-arguments ordering is enabled
- **THEN** the flag SHALL be displayed together with its value before positional arguments, preserving the existing flag/value relationship

### Requirement: Ordering preference does not alter command validity or input behavior

The ordering preference SHALL affect only the sequence of rendered and executed command tokens; it SHALL NOT change which inputs are required, how values are edited, or which flags and arguments are included.

#### Scenario: Reordering does not omit populated inputs

- **WHEN** a configured subcommand has populated required arguments and selected flags
- **THEN** the composed command SHALL contain every populated argument and every selected flag input exactly once

#### Scenario: Empty optional inputs remain omitted

- **WHEN** an optional argument or selected flag input has no value
- **THEN** the command SHALL omit that empty value regardless of the configured ordering preference
