## Why

The About modal currently leaves the live application state visible behind it, so background updates can make the modal backdrop change while it is open. It also points users to the source repository rather than the published documentation site, making the modal less useful as an entry point to Jutsu guidance.

## What Changes

- Freeze the rendered application backdrop when the About modal opens and keep that snapshot unchanged until the modal closes.
- Replace the repository URL shown in the About modal with `https://aliq80.github.io/jutsu/`.
- Preserve the existing About modal trigger, dismissal behavior, version display, and modal mutual-exclusion behavior.
- Add coverage for backdrop immutability and the documentation-site link.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `about-modal`: The About modal must display the published documentation URL and keep the background snapshot stable while it is open.

## Impact

- Affects About modal state handling and rendering in the Bubble Tea TUI, including the existing backdrop snapshot mechanism.
- Affects About modal content and its tests.
- No new dependencies, public APIs, or documentation-site build changes are required; the existing published site remains the link target.
