## Context

The help bar uses one style for its full-row width and left padding, and that
style currently also sets the Catppuccin Mantle background. Individual key
chips use a separate style with their own intentional surface background.

## Goals / Non-Goals

**Goals:**

- Make the full help-bar row and its left padding inherit the terminal
  background.
- Preserve help-key chip backgrounds, text styling, spacing, content, and
  width calculations.
- Remove the source of the visible full-row color without adding new styling
  abstractions.

**Non-Goals:**

- Do not remove the background from individual help-key chips.
- Do not change help hints, keyboard behavior, layout dimensions, or right-side
  badges.
- Do not alter modal, pane, command-bar, or other application backgrounds.

## Decisions

- Remove only the row-level background declaration from the existing help-bar
  style. Keep the style’s width and left padding because they control layout,
  not the surface color.
- Leave the key-chip style unchanged. Its background is deliberate emphasis
  for actionable keys and is not the full-row background at issue.
- Keep the current width calculation unchanged. With the row-level background
  removed, trailing spaces no longer need to paint a Mantle-colored strip, and
  the existing content alignment remains stable.

The alternative of removing all background styling from the help bar and its
children was rejected because it would reduce key discoverability and violate
the requirement to preserve chip emphasis.

## Risks / Trade-offs

- [The help bar loses its subtle visual separation from surrounding content] →
  Preserve key-chip styling and existing text colors so hints remain legible.
- [Nested styles may still emit background sequences] → Verify that only the
  intended key-chip backgrounds remain and that the row-level Mantle sequence
  is absent.
- [Terminal themes vary] → Validate inheritance without asserting a specific
  terminal RGB value.
