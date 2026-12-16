## ADDED Requirements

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
