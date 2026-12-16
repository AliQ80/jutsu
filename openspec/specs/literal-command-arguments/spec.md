# literal-command-arguments Specification

## Purpose

Ensure values entered by users are delivered to Jujutsu as literal arguments, without shell parsing changing their content or argument boundaries across any supported execution handoff.

## Requirements

### Requirement: Literal values remain single execution arguments

The system SHALL pass every non-empty positional and flag input value to the selected Jujutsu command as one argument whose contents exactly match the value entered by the user.

#### Scenario: Spaces are preserved
- **WHEN** an input value is `Martin von Zweigbergk`
- **THEN** Jujutsu receives it as one argument with the embedded space unchanged

#### Scenario: Shell metacharacters are preserved
- **WHEN** an input value contains `$`, quotes, semicolons, or backslashes
- **THEN** Jujutsu receives those characters literally, without expansion, grouping, command separation, or escape processing

### Requirement: Display text is independent from execution arguments

The system SHALL continue to present readable short and long command strings in the command bar, clipboard output, command recall, and execution output, without requiring display quoting to be passed to Jujutsu.

#### Scenario: Quoted display value executes without quote characters
- **WHEN** a value requiring display quoting is shown in the command bar
- **THEN** the display remains readable and Jujutsu receives the original unquoted value as one argument

### Requirement: All execution handoffs preserve literal values

The system SHALL preserve literal input values for normal execution, interactive TTY execution, and tmux or herdr execution.

#### Scenario: Normal command execution
- **WHEN** a composed command is non-interactive
- **THEN** its executable and arguments are invoked directly and input values are not interpreted by a shell

#### Scenario: Interactive TTY handoff
- **WHEN** a composed command requires an editor, picker, merge tool, or other interactive terminal
- **THEN** the existing TTY handoff runs the same literal executable and arguments

#### Scenario: Multiplexer handoff
- **WHEN** a composed command runs through tmux or herdr
- **THEN** the wrapper crosses the shell boundary using shell-safe quoting and each input value remains one literal argument

### Requirement: Existing command behavior remains compatible

The system SHALL retain color forcing for normal Jujutsu execution, remote Git failure and retry handling, command recall, interactive handoff behavior, and existing commit-message semantics.

#### Scenario: Normal Jujutsu output remains colored
- **WHEN** a normal Jujutsu command is executed through the captured-output path
- **THEN** the command receives the equivalent of `--color=always`

#### Scenario: Remote Git retry retains its invocation
- **WHEN** a remote Git command requires host-key or authentication handling and is retried
- **THEN** the retry uses the same literal arguments and the same readable command display

### Requirement: Menu command syntax preserves argument boundaries

The system SHALL execute catalog-defined menu choices containing multiple command tokens as separate arguments in their declared order, while preserving user-entered values as literal arguments under the existing input rules. The command bar, clipboard, recall, and output echo SHALL retain the readable command syntax.

#### Scenario: Help topic selection
- **WHEN** the user selects any of the bookmarks, config, filesets, glossary, revsets, templates, or tutorial help topics
- **THEN** execution SHALL receive `help`, `-k`, and the selected topic as three separate arguments after the executable and any global options
- **AND** the displayed command SHALL retain the form `jj help -k <topic>` without introducing whitespace into the topic value

#### Scenario: Nested utility command selection
- **WHEN** the user selects `util → backend name`
- **THEN** execution SHALL receive `util`, `backend`, and `name` as separate arguments
- **AND** the displayed command SHALL retain the form `jj util backend name`

#### Scenario: Literal input remains intact alongside catalog tokens
- **WHEN** a composed command includes catalog-defined command tokens and a non-variadic user input containing spaces or shell metacharacters
- **THEN** only the catalog syntax SHALL expand into command tokens
- **AND** the user input SHALL remain one literal argument with its contents unchanged
