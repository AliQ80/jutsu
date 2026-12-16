## Purpose

Keep Jutsu's jj command composer aligned with the jj 0.44.0 CLI so users can discover and invoke newly added functionality without being offered stale or misleading command metadata.

## ADDED Requirements

### Requirement: The composer exposes the jj 0.44.0 command surface

When jj 0.44.0 is the supported CLI version, Jutsu SHALL expose the release's new supported options and subcommands in the composer: `git clone --tag`, `git push --allow-conflicts`, `file search --name-only`, `file search -n`/`--line-number`, `run --passthrough`, `run --ignore-changes`, `run --ignore-errors`, `absorb -i`/`--interactive`, `absorb --tool`, and `tag track`/`tag untrack`. Jutsu SHALL NOT present the removed `git clone --fetch-tags` option as a supported choice.

#### Scenario: User selects a newly added flag

- **WHEN** a user navigates to any of the affected jj commands
- **THEN** the composer lists each applicable jj 0.44.0 flag with its correct value-input behavior and produces the corresponding CLI option when selected

#### Scenario: User selects a new tag subcommand

- **WHEN** a user navigates to `jj tag`
- **THEN** the composer offers both `track` and `untrack` alongside the existing tag operations

#### Scenario: Removed clone option is not offered

- **WHEN** a user navigates to `jj git clone`
- **THEN** the composer does not offer `--fetch-tags` and offers `--tag` instead

### Requirement: The composer describes jj 0.44.0 behavior changes

Jutsu SHALL communicate the externally relevant jj 0.44.0 behavior changes in the affected command help metadata: `file search` SHALL explain that matches are output by default and that `--name-only` restores file-name-only output; `git push --all` SHALL describe that tags are included; `git run` SHALL describe its default oldest-to-newest revision order and new execution controls; and tag-fetching help SHALL no longer describe tag selection as an undocumented legacy behavior.

#### Scenario: User reviews file-search help

- **WHEN** a user views the `file search` command or its options
- **THEN** the displayed help explains the v0.44.0 output format and identifies `--name-only` and `--line-number` as the controls for output detail

#### Scenario: User reviews push and run help

- **WHEN** a user views `git push --all` or `run`
- **THEN** the displayed help accurately describes tag inclusion for `--all`, oldest-to-newest processing, and the effects of passthrough, ignored changes, and ignored errors

### Requirement: The supported-version indicator identifies jj 0.44.0

Jutsu SHALL use jj 0.44.0 as its compatibility target so the version indicator distinguishes the supported release from older, same-minor, and incompatible jj installations according to the existing badge behavior.

#### Scenario: User runs Jutsu with jj 0.44.0

- **WHEN** Jutsu reads `jj --version` and the reported version is 0.44.0
- **THEN** the compatibility indicator treats the installed version as the exact supported release

### Requirement: Interactive jj 0.44.0 operations use a real terminal handoff

Selecting `absorb -i`/`--interactive` or `absorb --tool` SHALL cause Jutsu to execute the operation through the same interactive terminal handoff used by other jj editors and pickers, rather than capturing it as a non-interactive command.

#### Scenario: User invokes interactive absorb

- **WHEN** a user selects an interactive absorb option and executes the composed command
- **THEN** Jutsu hands the command a real terminal, returns focus after the operation exits, and reports the resulting command status through the normal output flow
