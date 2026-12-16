## MODIFIED Requirements

### Requirement: The composer exposes the jj 0.44.0 command surface

When jj 0.44.0 is the supported CLI version, Jutsu SHALL expose the release's new supported options and subcommands in the composer: `git clone --tag`, `git push --allow-conflicts`, `file search --name-only`, `file search -n`/`--line-number`, `run --passthrough`, `run --ignore-changes`, `run --ignore-errors`, `absorb -i`/`--interactive`, `absorb --tool`, and `tag track`/`tag untrack`. Jutsu SHALL NOT present the removed `git clone --fetch-tags` option as a supported choice.

Jutsu SHALL also expose every command, nested subcommand, and command-specific option represented by the checked-in `jj-zsh.sh` completion definition that is absent from the catalog, including `bench`, `debug`, Git colocation operations, `git remote`, `git root`, and `version`. Jutsu SHALL place `bench`, `debug`, and `version` in Tools, with `version` immediately before `help`; `git colocation` under Setup as a command whose subcommands are `enable`, `disable`, and `status`; `git root` under Setup's `git` command immediately after `git init`; and `git remote` under Sync as a command whose subcommands include `list`, `add`, `remove`, `rename`, and `set-url`. For existing commands, Jutsu SHALL offer all completion-defined option aliases and correct any option-name mismatch, including `log --revision`. Where jj defines multiple equivalent spellings, Jutsu SHALL retain every spelling in its metadata while designating one primary execution spelling; it SHALL execute the primary spelling deterministically and display the other spellings as accepted aliases. For promoted multi-token command groups, Jutsu SHALL pass each component of the command path as a separate executable argument while keeping the displayed command readable.

#### Scenario: User selects a newly added flag

- **WHEN** a user navigates to any of the affected jj commands
- **THEN** the composer lists each applicable jj 0.44.0 flag with its correct value-input behavior and produces the corresponding CLI option when selected

#### Scenario: User selects a new tag subcommand

- **WHEN** a user navigates to `jj tag`
- **THEN** the composer offers both `track` and `untrack` alongside the existing tag operations

#### Scenario: User selects a command missing from the prior catalog

- **WHEN** a user navigates to `jj bench`, `jj debug`, `jj git colocation`, `jj git remote`, `jj git root`, or `jj version`
- **THEN** the composer exposes the completion-defined subcommands and options in its specified category and builds the selected invocation

#### Scenario: User selects a Git remote operation

- **WHEN** a user navigates to the `git remote` command group
- **THEN** the composer exposes `list`, `add`, `remove`, `rename`, and `set-url` as its subcommands and builds an invocation such as `jj git remote add` with `git`, `remote`, and `add` as separate executable arguments

#### Scenario: User selects a Git colocation operation

- **WHEN** a user navigates to the `git colocation` command group
- **THEN** the composer exposes `enable`, `disable`, and `status` as its subcommands and builds an invocation such as `jj git colocation enable` with each command-path component as a separate executable argument

#### Scenario: User selects an option alias or corrected option name

- **WHEN** a user selects a completion-defined short alias or `jj log --revision`
- **THEN** the composer exposes every accepted spelling in its help metadata and emits the option's designated primary spelling in the built command string

#### Scenario: Removed clone option is not offered

- **WHEN** a user navigates to `jj git clone`
- **THEN** the composer does not offer `--fetch-tags` and offers `--tag` instead
