## Context

The command builder currently assembles a selected command as command names, positional arguments, selected flags, and flag values. The command catalog already stores subcommand metadata and the reported issue is limited initially to `config set`.

## Goals / Non-Goals

**Goals:**

- Add an explicit, reusable ordering preference at the `SubCommand` level.
- Enable the preference only for `config set` initially.
- Keep the default ordering unchanged for all other subcommands.
- Preserve the distinction between the execution form and the long display form of command tokens.

**Non-Goals:**

- No global reorder of all commands.
- No changes to `jj` command semantics, validation, or input collection.
- No ordering metadata for top-level `Command` values in this change.

## Decisions

### Store the preference on `SubCommand`

Add a boolean subcommand metadata field representing flags-before-positional-arguments ordering. This keeps the preference close to the catalog entry that owns the syntax and avoids matching on command names in the builder.

An enum or generalized token-order model was considered, but would add flexibility that is not required by the current behavior. A command-name special case was also considered, but would hide the syntax decision in control flow and make future opt-ins harder to discover.

### Reuse the existing token groups

The builder should continue producing the same token groups it does today: command names, positional arguments, selected flags, and flag input values. Only the concatenation order changes when the subcommand preference is enabled. This minimizes risk to quoting, aliases, required-input checks, and long/short command forms.

### Opt in `config set` only

The `config set` catalog entry will enable flags-before-arguments. `config unset`, `config list`, and unrelated subcommands will retain the current default until a later decision explicitly opts them in.

## Risks / Trade-offs

- [Risk] The new preference could accidentally apply to the wrong command when a top-level command has no subcommands. → [Mitigation] Resolve the active subcommand alongside its existing metadata and use the default ordering when no active subcommand preference exists.
- [Risk] Short and long command-bar forms could diverge in ordering. → [Mitigation] Apply the same selected ordering to both token slices while retaining their existing spelling differences.
- [Risk] A future command may need more than two ordering modes. → [Mitigation] Keep the initial field narrowly scoped; introduce a richer ordering model only when a concrete second ordering requirement justifies it.
