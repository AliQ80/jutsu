## MODIFIED Requirements

### Requirement: The composer exposes the jj 0.44.0 command surface

When jj 0.44.0 is the supported CLI version, Jutsu SHALL expose the release's new supported options and subcommands in the composer: `git clone --tag`, `git push --allow-conflicts`, `file search --name-only`, `file search -n`/`--line-number`, `run --passthrough`, `run --ignore-changes`, `run --ignore-errors`, `absorb -i`/`--interactive`, `absorb --tool`, and `tag track`/`tag untrack`. Jutsu SHALL NOT present the removed `git clone --fetch-tags` option as a supported choice.

Jutsu SHALL also expose every command, nested subcommand, and command-specific option represented by the checked-in `jj-zsh.sh` completion definition that is absent from the catalog, including `bench`, `debug`, Git colocation operations, `git remote set-url`, `git root`, and `version`. Jutsu SHALL place `bench`, `debug`, and `version` in Tools, with `version` immediately before `help`; `git colocation` and `git root` under Setup's `git` command, with `git root` immediately after `git init`; and `git remote set-url` under Sync's `git remote` command. For existing commands, Jutsu SHALL offer all completion-defined option aliases and correct any option-name mismatch, including `log --revision`. Where jj defines multiple equivalent spellings, Jutsu SHALL retain every spelling in its metadata while designating one primary execution spelling; it SHALL execute the primary spelling deterministically and display the other spellings as accepted aliases.

#### Scenario: User selects a newly added flag

- **WHEN** a user navigates to any of the affected jj commands
- **THEN** the composer lists each applicable jj 0.44.0 flag with its correct value-input behavior and produces the corresponding CLI option when selected

#### Scenario: User selects a new tag subcommand

- **WHEN** a user navigates to `jj tag`
- **THEN** the composer offers both `track` and `untrack` alongside the existing tag operations

#### Scenario: User selects a command missing from the prior catalog

- **WHEN** a user navigates to `jj bench`, `jj debug`, `jj git colocation`, `jj git remote set-url`, `jj git root`, or `jj version`
- **THEN** the composer exposes the completion-defined subcommands and options in its specified category and builds the selected invocation

#### Scenario: User selects an option alias or corrected option name

- **WHEN** a user selects a completion-defined short alias or `jj log --revision`
- **THEN** the composer exposes every accepted spelling in its help metadata and emits the option's designated primary spelling in the built command string

#### Scenario: Removed clone option is not offered

- **WHEN** a user navigates to `jj git clone`
- **THEN** the composer does not offer `--fetch-tags` and offers `--tag` instead
