## Why

Promoted command groups whose catalog names contain spaces are displayed as valid jj commands but passed to jj as a single argument, so execution fails with an unrecognized-subcommand error. Correctly emitting their command-path tokens will make these catalog entries executable through every supported handoff.

## What Changes

- Ensure promoted multi-token command groups are passed to jj as separate command-path arguments while preserving readable command display and literal user-supplied values.
- Cover the affected `git remote`, `git colocation`, `debug object`, and `debug watchman` groups.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `jj-vcs-compatibility`: Specify that promoted command groups are composed into executable arguments as separate command-path tokens, not a single space-containing argument.
- `debug-command-catalog`: Require the same executable argument behavior for `debug object` and `debug watchman` groups.

## Impact

- `model.go` command invocation composition and its unit tests.
- Normal, interactive, and multiplexer execution paths, all of which consume the composed argv.
- The `jj-vcs-compatibility` behavior specification; no API or dependency changes.
