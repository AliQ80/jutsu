## Why

The command bar currently renders positional arguments before selected flags for every subcommand. For `jj config set`, this produces a technically valid but visually awkward command such as `jj config set my.option true --user`, whereas users naturally expect the config-scope flag to appear before the name and value.

## What Changes

- Add per-subcommand ordering metadata for placing selected flags before positional arguments.
- Opt `jj config set` into flags-before-arguments ordering.
- Preserve the existing argument ordering for all other commands and subcommands unless they explicitly opt in later.
- Keep execution semantics unchanged; this changes the composed command's presentation/order only.

## Capabilities

### New Capabilities

- `command-composition-ordering`: Configure and present subcommand flags and positional arguments in an intentional order.

### Modified Capabilities

None.

## Impact

- Affects the command catalog's subcommand metadata and the shared command-string builder.
- `jj config set` will be displayed as `jj config set --user NAME VALUE` (or the equivalent repo/workspace scope) instead of placing the scope flag after its positional arguments.
- No new dependencies, external APIs, or changes to `jj` invocation semantics are required.
