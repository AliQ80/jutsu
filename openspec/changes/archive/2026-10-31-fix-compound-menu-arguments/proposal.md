## Why

Selecting a help topic in Jutsu passes `-k revsets` as one argument, causing jj to reject the keyword with a leading space. The `util → backend name` choice likewise passes a compound subcommand as one argument and fails.

## What Changes

- Expand catalog-defined compound subcommand values into separate execution arguments.
- Restore all seven help-topic choices and `util backend name` while retaining readable command previews.
- Add regression coverage for these eight choices and preserve literal user input boundaries.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `literal-command-arguments`: Distinguish catalog-defined command syntax tokens from literal user-entered values when constructing execution arguments.

## Impact

The subcommand composition path in `model.go`, catalog metadata conventions in `jj_commands.go`, and invocation tests are affected. No new dependencies or changes to input editing or execution handoff APIs are required.
