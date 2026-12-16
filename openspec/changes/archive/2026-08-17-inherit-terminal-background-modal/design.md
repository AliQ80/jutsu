## Context

The modal presentation currently combines a rounded peach border, padding, and
an explicit Catppuccin Base background. The same shared style is used by the
About, authentication, and SSH host-key modals, while the surrounding
application generally leaves the terminal background visible.

## Goals / Non-Goals

**Goals:**

- Make every modal using the shared presentation inherit the terminal’s
  background.
- Keep the existing border, padding, foreground styling, modal content, and
  backdrop composition unchanged.
- Avoid adding a replacement abstraction or dependency for a single style
  change.

**Non-Goals:**

- Do not redesign modal dimensions, colors, controls, or backdrop dimming.
- Do not change the backgrounds of panes or the command/help bars.
- Do not split the shared style into modal-specific styles.

## Decisions

- Remove only the shared modal style’s explicit background declaration. This is
  the smallest change that makes the terminal’s configured background visible
  and keeps all other modal styling intact.
- Apply the change to the shared style rather than creating an About-only style.
  The requested behavior is explicitly about the shared modal background, and
  keeping one presentation rule ensures the related modals remain consistent.
- Validate the rendered About modal and the other two shared-style modals for
  retained borders/content and absence of the fixed background escape sequence.

The alternative of adding a separate transparent About style was rejected
because it would leave the shared-style modals inconsistent and add an
unnecessary second presentation rule.

## Risks / Trade-offs

- [All shared-style modals change appearance] → Validate all three modal paths,
  not only About, and preserve the existing border and foreground assertions.
- [Terminal themes vary] → Treat the terminal default background as the
  intended source of truth rather than asserting a particular RGB value.
- [The modal interior no longer visually masks the dimmed backdrop] → Keep the
  existing backdrop and overlay logic unchanged; verify the result in a real
  terminal as well as through rendering tests.
