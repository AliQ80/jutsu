## Why

The help bar presents the same actions in different orders depending on the focused pane, making the hints harder to scan and compare. The docs pane also supports quitting but does not advertise that action. A consistent ordering will make the help bar predictable while preserving pane-specific actions.

## What Changes

- Establish a consistent semantic ordering for help hints: pane-specific actions, copy/content actions, finalize, back, global actions, about, and quit.
- Apply the ordering consistently across composer, output, docs, command-bar, and inputs contexts.
- Keep contextual hints after a visual separator with a stable order.
- Advertise `q quit` in the docs pane, where the key is already supported.
- Add exact-order coverage so future hint changes cannot silently reintroduce inconsistent ordering.

## Capabilities

### New Capabilities

- `help-bar-hint-order`: Defines the consistent ordering and availability of keyboard hints across focused panes.

### Modified Capabilities

<!-- No existing capabilities are defined in this repository. -->

## Impact

- Affects help-bar rendering in `view.go`.
- Extends help-bar unit coverage in `unit_helpbar_test.go`.
- No command behavior, key bindings, external APIs, or dependencies change.
