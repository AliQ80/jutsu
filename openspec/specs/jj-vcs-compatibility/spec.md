# jj-vcs-compatibility Specification

## Purpose

Keep Jutsu's jj command composer aligned with the supported jj CLI so users can discover and invoke newly added functionality without being offered stale or misleading command metadata.

## Requirements

### Requirement: The composer exposes the supported jj command surface

Jutsu SHALL expose the supported command surface and aliases established for jj 0.44.0 and the documented additions in jj 0.46.0 and jj 0.47. The retained jj 0.44.0 additions SHALL include `git clone --tag`, `git push --allow-conflicts`, `file search --name-only`, `file search -n`/`--line-number`, `run --passthrough`, `run --ignore-changes`, `run --ignore-errors`, `absorb -i`/`--interactive`, `absorb --tool`, and `tag track`/`tag untrack`; Jutsu SHALL NOT offer the removed `git clone --fetch-tags` option.

Jutsu SHALL expose every command, nested subcommand, and command-specific option represented by the checked-in `jj-zsh.sh` completion definition, except `restore -r`/`--revision`, which jj always rejects, `converge -i`/`--interactive`, and undescribed option spellings of a positional input that the catalog already offers, including `bench`, `debug`, Git colocation operations, `git remote`, `git root`, and `version`. Jutsu SHALL place `bench`, `debug`, and `version` in Tools, with `version` immediately before `help`; `git colocation` under Setup as a command whose subcommands are `enable`, `disable`, and `status`; `git root` under Setup's `git` command immediately after `git init`; and `git remote` under Sync as a command whose subcommands include `list`, `add`, `remove`, `rename`, and `set-url`. For promoted multi-token command groups, Jutsu SHALL pass each command-path component as a separate executable argument while keeping the displayed command path readable. For existing commands, Jutsu SHALL offer all completion-defined option aliases and correct any option-name mismatch, including `log --revision`. Where jj defines multiple equivalent spellings, Jutsu SHALL retain every spelling in its metadata while designating one primary execution spelling; it SHALL execute the primary spelling deterministically and display the other spellings as accepted aliases.

Jutsu SHALL additionally expose jj 0.46.0's `converge` with `-r`/`--revision` and `--no-interactive` but not completion-only `-i`; `file edit` and `file delete`; `workspace remove`; and `util diff` with positional paths. It SHALL expose `--file <PATH>` for config `edit`, `set`, and `unset` as a mutually exclusive target alongside `--user`, `--repo`, and `--workspace`; `undo`/`redo --allow-cross-workspace`; `bisect run --trust-endpoints`; `workspace add --colocate`/`--no-colocate` as mutually exclusive choices; and `run --sparse-patterns`. The composer SHALL preserve required arguments and positional argument ordering, and SHALL NOT offer options absent from the supported CLI.

Jutsu SHALL additionally expose jj 0.47's `file search --skip-binary` and `file search --binary-as-text` as mutually exclusive options. Each SHALL remain combinable with `--name-only` and with `-n`/`--line-number`.

Jutsu SHALL NOT offer `restore -r`/`--revision`, which jj always rejects. It SHALL offer `-s`/`--summary`, `--stat`, `--types` and `--name-only` for `util diff` as mutually exclusive options. It SHALL require the operation for `operation integrate` and the new name for `workspace rename`. It SHALL offer `operation revert --what` and describe it as experimental, SHALL show both `-f`/`--from` and `-t`/`--to` for `bookmark move`, and SHALL show the short name `d` for `bookmark delete`.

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

#### Scenario: User chooses how file search treats binary files
- **WHEN** a user selects `--skip-binary` or `--binary-as-text` for `jj file search`
- **THEN** the composer adds that option and does not compose the other one in the same command

#### Scenario: User chooses an output option for utility diff
- **WHEN** a user selects `-s`, `--stat`, `--types` or `--name-only` for `jj util diff`
- **THEN** the composer adds that option, describes it as `jj diff` does, and does not compose another of the four in the same command

#### Scenario: User opens restore
- **WHEN** a user navigates to `jj restore`
- **THEN** the composer offers `--from`, `--into` and `--changes-in`, but not `-r`

#### Scenario: Required value is missing
- **WHEN** a user tries to execute `jj operation integrate` without an operation or `jj workspace rename` without a new name
- **THEN** Jutsu marks the empty field and does not run the command

#### Scenario: User limits what an operation revert restores
- **WHEN** a user selects `--what` for `jj operation revert` and enters `repo`
- **THEN** the composer builds the command with that value, and the help says that the option is experimental

#### Scenario: User reviews converge and bookmark delete labels
- **WHEN** a user reviews `jj converge` or `jj bookmark delete`
- **THEN** the help shows `-r, --revision` for converge and the alias `d` for bookmark delete

#### Scenario: User reviews bookmark move options
- **WHEN** a user reviews `jj bookmark move`
- **THEN** the help shows `-f, --from` and `-t, --to`

### Requirement: The composer describes supported jj behavior

Command, argument and option help SHALL use the text of the supported jj's own help, without corrections or additions by Jutsu. An option that jj accepts but leaves out of its help SHALL use jj's text for the same option of another command. Jutsu SHALL retain the jj 0.44.0 help details: `file search` matches are output by default and `--name-only` restores file-name-only output; `git push --all` includes tags; `run` processes revisions oldest-to-newest by default and describes the effects of passthrough, ignored changes, and ignored errors; and tag-fetching help does not describe tag selection as an undocumented legacy behavior. Jutsu SHALL also communicate relevant jj 0.46.0 behavior in affected command help: `converge` may prompt by default and `--no-interactive` avoids prompting; and `workspace remove` removes the workspace with the specified name and deletes its corresponding directory. Jutsu SHALL also communicate relevant jj 0.47 behavior: `resolve` and its `--tool` option describe the built-in `:editor` tool, which opens the conflict markers in the user's text editor and supports conflicts with any number of sides; `config gc` covers both repo and workspace config directories; and `file search` describes both binary-file options.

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
- **THEN** the help shows jj's own text for each, and says that remove deletes the directory corresponding to the named workspace

#### Scenario: User reviews git push help
- **WHEN** a user reviews `jj git push`
- **THEN** the help and the `--remote` description show jj's own text

#### Scenario: User reviews resolve help
- **WHEN** a user reviews `jj resolve` or its `--tool` option
- **THEN** the help names the built-in `:editor` tool and says that it opens the conflict markers in the text editor

#### Scenario: User reviews config gc help
- **WHEN** a user reviews `jj config gc`
- **THEN** the help says that it finds repo and workspace config directories whose paths no longer exist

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

### Requirement: Next and prev can ask which commit to target

When composed `next` or `prev` has one possible target, Jutsu SHALL run it directly without opening a terminal. When jj has to ask which commit to target, Jutsu SHALL run the same command in a real terminal without a further confirmation, so the user can answer there. Afterwards Jutsu SHALL return focus and show the outcome in the output pane. Any other failure of `next` or `prev` SHALL appear in the output pane as usual.

#### Scenario: One possible target
- **WHEN** a user executes `next` or `prev` and there is one possible target
- **THEN** the command finishes inside Jutsu and no terminal opens

#### Scenario: Several possible targets
- **WHEN** a user executes `next` or `prev` and there are several possible targets
- **THEN** a real terminal shows jj's list and question, the user's answer moves the working copy to that commit, and Jutsu shows the result

#### Scenario: User cancels the question
- **WHEN** the user cancels jj's question
- **THEN** the working copy stays where it was, Jutsu shows jj's message, and the terminal does not open again

#### Scenario: Another failure
- **WHEN** `next` or `prev` fails for a reason other than the question, such as no descendant
- **THEN** Jutsu shows the error in the output pane and opens no terminal

### Requirement: The supported-version indicator identifies jj 0.47

Jutsu SHALL use jj 0.47.1 as its compatibility target. The jj status mark SHALL be a green `●` when the installed major and minor version match the target, a red `▲` when they do not, and a grey `●` when the installed version is unknown or cannot be read.

#### Scenario: User runs Jutsu with a supported jj
- **WHEN** the installed version is 0.47.0 or 0.47.1, with or without a build code after it
- **THEN** the indicator shows a green `●`

#### Scenario: Installed jj is newer or older
- **WHEN** the installed version is 0.48.0 or 0.46.0
- **THEN** the indicator shows a red `▲`

#### Scenario: Installed version is unknown
- **WHEN** jj cannot be run, its version has not been read yet, or its reply has no readable version
- **THEN** the indicator shows a grey `●`
