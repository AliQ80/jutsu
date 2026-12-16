## Why

Mandatory flags are displayed as locked-on options, but keyboard and mouse focus can currently land on them. This makes the FLAGS pane appear interactive when the highlighted item cannot be changed.

## What Changes

- Treat non-mandatory flags as the only navigable FLAGS-pane items.
- Skip mandatory flags when entering the FLAGS pane and when moving up or down within it.
- Keep the FLAGS pane unfocused when the current command has only mandatory flags.
- Preserve mandatory flags in the list as visible, selected, non-toggleable entries.
- Cover mixed, all-mandatory, wrapping, and alternate focus-entry paths with tests.

## Capabilities

### New Capabilities

- `flag-focus-navigation`: Defines which command flags may receive focus and how focus behaves when no selectable flags exist.

### Modified Capabilities

<!-- None. -->

## Impact

- Affects composer focus transitions, FLAGS-pane keyboard navigation, mouse focus entry, restored composer state, and related unit tests.
- No command syntax, flag selection semantics, or external dependencies change.
