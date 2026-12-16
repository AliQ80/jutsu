## 1. Catalog and command-builder support

- [x] 1.1 Add a subcommand-level flag-before-arguments ordering field to the command metadata model.
- [x] 1.2 Enable the ordering field only on the `config set` catalog entry.
- [x] 1.3 Update command composition to apply the configured order to both short and long command-bar strings while preserving existing token formatting and omissions.

## 2. Verification

- [x] 2.1 Add or update focused tests covering `config set` with each scope flag and populated `NAME`/`VALUE` arguments.
- [x] 2.2 Verify that subcommands without the preference retain positional-arguments-before-flags ordering, including `config unset` and a representative unrelated subcommand.
- [x] 2.3 Run the relevant Go tests and formatting checks, then confirm the composed command remains executable by `jj`.
