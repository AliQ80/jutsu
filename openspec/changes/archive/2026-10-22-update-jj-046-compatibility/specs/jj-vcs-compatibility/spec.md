## REMOVED Requirements

### Requirement: The composer exposes the jj 0.44.0 command surface

**Reason**: The compatibility target is moving to jj 0.46.0, and this release-specific contract is superseded by the updated command-surface requirement below.
**Migration**: Use the jj 0.46.0 command-surface requirement, which retains the still-valid 0.44.0 catalog contract and adds the 0.46.0 surface.

### Requirement: The composer describes jj 0.44.0 behavior changes

**Reason**: The compatibility target is moving to jj 0.46.0, and the release-specific help contract is superseded by the updated behavior-description requirement below.
**Migration**: Use the jj 0.46.0 behavior-description requirement, which retains the still-valid 0.44.0 help details and adds the relevant 0.46.0 semantics.

### Requirement: The supported-version indicator identifies jj 0.44.0

**Reason**: jj 0.44.0 is no longer the supported compatibility target.
**Migration**: Treat jj 0.46.0 as the exact supported version under the updated version-indicator requirement.

### Requirement: Interactive jj 0.44.0 operations use a real terminal handoff

**Reason**: This release-specific requirement is superseded by the updated interactive-operations requirement for jj 0.46.0.
**Migration**: Use the updated requirement, which preserves the interactive absorb handoff and includes the new interactive operations.

## ADDED Requirements

### Requirement: The composer exposes the jj 0.46.0 command surface

When jj 0.46.0 is the supported CLI version, Jutsu SHALL expose the supported command surface and aliases established for jj 0.44.0 and the documented additions in jj 0.46.0. The retained jj 0.44.0 additions SHALL include `git clone --tag`, `git push --allow-conflicts`, `file search --name-only`, `file search -n`/`--line-number`, `run --passthrough`, `run --ignore-changes`, `run --ignore-errors`, `absorb -i`/`--interactive`, `absorb --tool`, and `tag track`/`tag untrack`; Jutsu SHALL NOT offer the removed `git clone --fetch-tags` option.

Jutsu SHALL expose every command, nested subcommand, and command-specific option represented by the checked-in `jj-zsh.sh` completion definition that is absent from the catalog, including `bench`, `debug`, Git colocation operations, `git remote`, `git root`, and `version`. Jutsu SHALL place `bench`, `debug`, and `version` in Tools, with `version` immediately before `help`; `git colocation` under Setup as a command whose subcommands are `enable`, `disable`, and `status`; `git root` under Setup's `git` command immediately after `git init`; and `git remote` under Sync as a command whose subcommands include `list`, `add`, `remove`, `rename`, and `set-url`. For promoted multi-token command groups, Jutsu SHALL pass each command-path component as a separate executable argument while keeping the displayed command path readable. For existing commands, Jutsu SHALL offer all completion-defined option aliases and correct any option-name mismatch, including `log --revision`. Where jj defines multiple equivalent spellings, Jutsu SHALL retain every spelling in its metadata while designating one primary execution spelling; it SHALL execute the primary spelling deterministically and display the other spellings as accepted aliases.

Jutsu SHALL additionally expose jj 0.46.0's `converge` with `-r`/`--revision` and `--no-interactive` but not completion-only `-i`; `file edit` and `file delete`; `workspace remove`; and `util diff` with positional paths. It SHALL expose `--file <PATH>` for config `edit`, `set`, and `unset` as a mutually exclusive target alongside `--user`, `--repo`, and `--workspace`; `undo`/`redo --allow-cross-workspace`; `bisect run --trust-endpoints`; `workspace add --colocate`/`--no-colocate` as mutually exclusive choices; and `run --sparse-patterns`. The composer SHALL preserve required arguments and positional argument ordering, and SHALL NOT offer options absent from the supported CLI.

#### Scenario: User selects a newly added flag
- **WHEN** a user navigates to any affected jj command
- **THEN** the composer lists each applicable supported flag with its correct value-input behavior and produces the corresponding CLI option

#### Scenario: User selects a new tag subcommand
- **WHEN** a user navigates to `jj tag`
- **THEN** the composer offers both `track` and `untrack` alongside the existing tag operations

#### Scenario: User selects a command missing from the prior catalog
- **WHEN** a user navigates to `jj bench`, `jj debug`, `jj git colocation`, `jj git remote`, `jj git root`, or `jj version`
- **THEN** the composer exposes the completion-defined subcommands and options in the specified category and builds the selected invocation

#### Scenario: User selects a Git remote operation
- **WHEN** a user navigates to the `git remote` command group
- **THEN** the composer exposes `list`, `add`, `remove`, `rename`, and `set-url` and builds invocations such as `jj git remote add` with each command-path component as a separate executable argument

#### Scenario: User selects a Git colocation operation
- **WHEN** a user navigates to the `git colocation` command group
- **THEN** the composer exposes `enable`, `disable`, and `status` and builds invocations with each command-path component as a separate executable argument, outside the unrelated `git` command entry

#### Scenario: User selects an option alias or corrected option name
- **WHEN** a user selects a completion-defined short alias or `jj log --revision`
- **THEN** the composer exposes every accepted spelling in its help metadata and emits the designated primary spelling in the built command string

#### Scenario: Removed clone option is not offered
- **WHEN** a user navigates to `jj git clone`
- **THEN** the composer does not offer `--fetch-tags` and offers `--tag` instead

#### Scenario: User composes a jj 0.46.0 workflow
- **WHEN** a user navigates to one of the new jj 0.46.0 commands or options
- **THEN** the composer presents its documented command path, options, and positional inputs and produces a valid invocation

#### Scenario: User selects a configuration file target
- **WHEN** a user selects `--file <PATH>` for `jj config edit`, `set`, or `unset`
- **THEN** the composer requires a path value and does not compose another target selector (`--user`, `--repo`, or `--workspace`) in the same command

#### Scenario: User selects workspace colocation behavior
- **WHEN** a user selects `--colocate` or `--no-colocate` for `jj workspace add`
- **THEN** the composer does not compose the other mutually exclusive option

#### Scenario: User composes utility diff paths
- **WHEN** a user supplies paths to `jj util diff`
- **THEN** Jutsu places them as positional arguments rather than converting them to flags

#### Scenario: User chooses converge interaction mode
- **WHEN** a user composes `jj converge`
- **THEN** the composer offers `-r`/`--revision` and `--no-interactive`, but not completion-only `-i`

### Requirement: The composer describes jj 0.46.0 behavior changes

Jutsu SHALL retain the jj 0.44.0 help details: `file search` matches are output by default and `--name-only` restores file-name-only output; `git push --all` includes tags; `run` processes revisions oldest-to-newest by default and describes the effects of passthrough, ignored changes, and ignored errors; and tag-fetching help does not describe tag selection as an undocumented legacy behavior. Jutsu SHALL also communicate relevant jj 0.46.0 behavior in affected command help: `converge` may prompt by default and `--no-interactive` avoids prompting; `workspace forget` removes the corresponding Git worktree if one exists; `workspace root` and `workspace list` show unreachable recorded paths, with warnings from `workspace root`; `workspace remove` removes the workspace with the specified name and deletes its corresponding directory; and `git push` accepts remote patterns and multiple remotes. Help SHALL describe the CLI's multi-remote support without implying that Jutsu composes repeatable `--remote` values.

#### Scenario: User reviews file-search help
- **WHEN** a user views `file search` or its options
- **THEN** the displayed help explains the default match output and identifies `--name-only` and `--line-number` as output-detail controls

#### Scenario: User reviews push and run help
- **WHEN** a user views `git push --all` or `run`
- **THEN** the displayed help accurately describes tag inclusion, oldest-to-newest processing, and the effects of passthrough, ignored changes, and ignored errors

#### Scenario: User reviews converge help
- **WHEN** a user reviews `jj converge`
- **THEN** the help distinguishes its potentially prompting default from `--no-interactive`

#### Scenario: User reviews workspace lifecycle help
- **WHEN** a user reviews workspace forget, root, list, or remove
- **THEN** the help describes Git worktree removal, warnings from workspace root for unreachable recorded paths, and that remove deletes the directory corresponding to the named workspace

#### Scenario: User reviews git push help
- **WHEN** a user reviews `jj git push`
- **THEN** the help accurately describes remote-pattern and multi-remote CLI behavior without promising repeatable `--remote` composition

### Requirement: The supported-version indicator identifies jj 0.46.0

Jutsu SHALL use jj 0.46.0 as its compatibility target so the version indicator distinguishes the supported release from older, same-minor, and incompatible jj installations according to the existing badge behavior.

#### Scenario: User runs Jutsu with jj 0.46.0
- **WHEN** Jutsu reads `jj --version` and the reported version is 0.46.0
- **THEN** the compatibility indicator treats the installed version as the exact supported release

### Requirement: Interactive jj operations use a real terminal handoff

Selecting `absorb -i`/`--interactive` or `absorb --tool` SHALL execute through the established interactive terminal handoff. Selecting `converge` in its default potentially prompting mode or `file edit` SHALL also use a real terminal handoff. Selecting `converge --no-interactive` SHALL not require an interactive handoff solely because it is converge. The handoff SHALL return focus after the operation exits and report its status through the normal output flow.

#### Scenario: User invokes interactive absorb
- **WHEN** a user selects an interactive absorb option and executes the composed command
- **THEN** Jutsu hands the command a real terminal, returns focus after it exits, and reports the resulting command status through the normal output flow

#### Scenario: User invokes prompting converge
- **WHEN** a user executes composed `jj converge` without `--no-interactive`
- **THEN** Jutsu hands the command a real terminal, returns focus after it exits, and reports the resulting status through the normal output flow

#### Scenario: User invokes non-interactive converge
- **WHEN** a user executes composed `jj converge --no-interactive`
- **THEN** Jutsu runs it without an interactive terminal handoff solely on account of the command being converge

#### Scenario: User invokes file edit
- **WHEN** a user executes composed `jj file edit`
- **THEN** Jutsu gives the editor operation a real terminal and resumes normal output flow after it exits
