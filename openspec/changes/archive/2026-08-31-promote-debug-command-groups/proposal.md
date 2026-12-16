## Why

The command composer currently places `debug object` and `debug watchman` beneath the subcommand pane as labels such as `object commit` and `watchman status`. This makes the hierarchy inconsistent with the existing promoted `git remote` pattern and makes users navigate two command words as though they were one subcommand.

Promoting the two command groups into the command pane will make the hierarchy match the actual `jj` command structure while leaving the resulting command lines unchanged.

## What Changes

- Add `debug object` and `debug watchman` as command-pane entries under Tools.
- Move the existing object operations (`commit`, `file`, `operation`, `symlink`, `tree`, and `view`) under `debug object` subcommands.
- Move the existing Watchman operations (`status`, `query-clock`, `query-changed-files`, and `reset-clock`) under `debug watchman` subcommands.
- Preserve generated command output such as `jj debug object view` and `jj debug watchman status`.
- Update catalog and command-builder tests to cover the promoted hierarchy.

## Capabilities

### New Capabilities

- `debug-command-catalog`: Provides an accurate, navigable command hierarchy for grouped `jj debug` commands.

### Modified Capabilities

- None.

## Impact

The change is limited to the static command catalog and its unit tests. It affects Tools-pane navigation, subcommand display, argument/flag selection for the moved entries, and composed command strings; it introduces no dependency or external API changes.
