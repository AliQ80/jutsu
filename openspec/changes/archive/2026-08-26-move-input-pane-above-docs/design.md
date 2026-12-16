## Context

The normal frame currently computes vertical boundaries for the composer, docs area, and inputs area, then joins those rendered sections in composer/docs/inputs order. The requested layout changes only that order while retaining the current composer and input height allocation.

## Approach

1. Keep the existing vertical boundary calculation and input sizing rules.
2. Treat the existing input boundary as the end of the input section rather than the start of it.
3. Render the left column as:

   ```text
   composer
   inputs
   docs (remaining height)
   ```

4. Continue using the existing docs viewport dimensions for the docs section's resulting height.
5. Leave enlarged output/docs branches and all key handling unchanged.

## Layout Model

```text
bottom = terminal height - command bar - help bar
inputs height = existing active-input allocation
composer height = existing composer allocation
docs height = bottom - composer height - inputs height
```

The docs pane is the flexible section. No new state, abstraction, dependency, or public interface is needed.

## Compatibility and Risks

- Focus identifiers and input/docs key handlers remain unchanged because visual order is independent of focus state.
- Docs enlargement continues to use its existing full-frame branch.
- The main risk is fixed-height lipgloss wrapping after the reorder; existing dimension helpers and sizing conventions should be reused and the rendered frame should be checked at narrow terminal sizes.

## Verification

- Exercise the normal view with commands having required, optional, and no inputs.
- Verify input focus, editing, validation flash, docs scrolling, docs focus, and docs enlargement.
- Run the project's Go test suite and inspect narrow-terminal rendering if available.
