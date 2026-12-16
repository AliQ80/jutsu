## Context

See `proposal.md` for motivation and the delta specs for behavior. Jutsu already batches non-blocking startup commands into Bubble Tea initialization, records their results in model state, and renders both a fixed help bar and a modal over the application frame. The help bar is width-sensitive and must not gain update text.

## Goals / Non-Goals

**Goals:**
- Fetch and compare Jutsu's latest GitHub release without delaying TUI startup.
- Preserve update state for the session and make its presentation robust across terminal widths.
- Reuse the existing About modal for release details.

**Non-Goals:**
- Automatically download or install a release.
- Poll for releases after startup, persist notification state, or add user configuration.
- Notify development builds whose running version cannot be compared reliably.
- Add native desktop notifications or new dependencies.

## Decisions

### Use the GitHub latest-release endpoint with a bounded standard-library HTTP request

The startup command will request the latest published release from `https://api.github.com/repos/AliQ80/jutsu/releases/latest`, decode only the tag name and HTML URL, and return a model message. A short request timeout ensures offline or slow networks cannot make startup appear hung.

The GitHub API is the canonical source for the project’s published releases and avoids shelling out to another tool. The standard library is sufficient, avoiding a dependency for one small JSON response. The request will identify Jutsu with a User-Agent because GitHub expects one.

Alternative considered: querying git tags from the current checkout. This only describes the local source tree and cannot discover a released version newer than an installed binary.

### Compare normalized semantic release versions only

The check will normalize an optional leading `v`, parse major/minor/patch numeric components, and only announce a strictly later release. An unknown, development, malformed, prerelease, or otherwise non-comparable running version is treated as ineligible for notification.

This prevents false update notices for `dev` and keeps the comparison deliberately narrow until prerelease policy is explicitly needed.

Alternative considered: lexical tag comparison. It misorders versions such as `v0.10.0` and `v0.9.0`.

### Add a conditional frame row instead of extending the help bar

When update state exists, rendering adds one full-width row immediately above the existing help bar. The row is persistent for the process lifetime. Its renderer selects full, compact, or absent text based on terminal width before applying any fixed-width style, preventing Lip Gloss word wrapping from increasing frame height.

The rest of the frame height calculation will reserve this row only when it is actually rendered, so the normal frame is unchanged when no update exists. If no safe text fits, the row is omitted and update information remains available from the About modal.

Alternative considered: appending notice text to the help bar. The bar already has competing left and right content and only clamps its gap, so this can wrap or crowd existing hints.

### Reuse the About modal for details

The model retains the latest version and GitHub HTML URL when a newer release is found. The existing `?` modal uses that optional state to display the information; it remains unchanged for all other cases.

Alternative considered: a second update modal. It adds another modal state and interrupts startup for information the user can act on later.

## Risks / Trade-offs

- [GitHub API is unavailable or rate-limited] → Treat all lookup and decoding errors as silent no-update outcomes; no retry is attempted during the session.
- [Terminal widths vary while the app is open] → Re-evaluate the safe update-row representation on every render after a resize.
- [Release tags evolve beyond stable `vMAJOR.MINOR.PATCH`] → Suppress the notice rather than guess; expand the parser only if a release policy requires prerelease support.
- [The extra row reduces vertical space] → Render it only for a real update and omit it when width cannot safely support a message.

## Migration Plan

No data migration or compatibility transition is required. The feature is additive and can be rolled back by removing the startup lookup and conditional rendering; release lookup failures already degrade to the existing UI.
