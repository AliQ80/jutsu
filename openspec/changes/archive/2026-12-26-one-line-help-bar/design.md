# Design

## Context

`renderHelpBar` in `view.go` joins the hints, the copy feedback, `📂 <cwd>` and `renderVersionBadge()`, then renders them with a fixed Lip Gloss width. That width wraps instead of clipping, while the layout reserves one row. See `proposal.md` for the motivation.

## Goals / Non-Goals

**Goals:** fit the content before styling it to a width; keep one source of truth for the jj status, used by the bar and About.

**Non-Goals:** changing hint words, order or spacing; changing the update row; changing the layout below 80 columns beyond keeping the bar on one line.

## Screens

Wide:

```
 d/D docs  o/O output  tab finalize  g global  ? about  q quit          📂 jutsu  ●
```

Folder shortened, then hidden with the hints cut:

```
 … ? about  q quit | r recall  📂 jutsu-…-fixes  ●
 d/D docs  o/O output  tab finalize  g global  ? about  q quit | i…  ▲
```

About, with example values. The update details and action stay below, as now:

```
                Jutsu

folder    jutsu-small-fixes
jutsu     v0.10.2  up to date
jj        v0.47.1  newer than the supported v0.46.0
https://aliq80.github.io/jutsu/
```

Status words for Jutsu: `up to date`, `update available`, `could not check for updates`, `checking for updates…`, `source build, not checked`. For jj: `works with Jutsu`, `newer than the supported v0.46.0`, `older than the supported v0.46.0`, and `version not found (supported: v0.46.0)`.

## Decisions

1. **What gives way, in order:** empty gap, folder name in the middle, whole folder badge, then hints from the right. The jj mark stays, because the user wants it at all sizes. Below 80 columns it is best effort; the one-line rule still holds. Alternative: drop the mark before cutting a hint. That saves 2 columns (107 instead of 109 for all hints) but hides the mark exactly when a mismatch may matter.
2. **Widths:** the right side is `📂 ` + name + 2 spaces + mark, with at least 1 space after the hints. `jutsu` fits whole from hint width + 14 columns: 82 for basic composer hints, 119 in the busiest case.
3. **Shortening:** measure terminal cells, not bytes. The `…` takes one cell; split the rest evenly and give the odd cell to the beginning. At least 7 cells, so 3 remain on each side.
4. **Copy feedback** keeps its place after the hints. Its width is reserved before the hints are cut, so a cut never removes it.
5. **Shape and colour:** a red `▲` instead of a red `●`, so the state does not depend on colour alone. Both take one cell.
6. **jj status:** one function returns works, older, newer or unknown from major and minor. An unreadable version is unknown, not 0.0.0. The yellow style is then unused and is removed.
7. **Release check result:** the existing check currently returns the same empty result for "current", "failed" and "source build". Return a status with it and keep it in the model. No second request. Only a newer release shows the update row, as now.

## Risks / Trade-offs

- [Existing tests find the badge by its version text] → Update them to the new content; do not loosen checks on width, position or colour.
- [`▲` and `●` can take two cells in some terminal settings] → `●` already has this risk today; `▲` is in the same class.
- [Extra About lines on a short terminal] → The modal already drops blank lines when short. Verify at 80×24 with an update in progress that the actions stay visible.
- [Users miss the version number in the bar] → It is one key away, and the red mark still shows a mismatch.
