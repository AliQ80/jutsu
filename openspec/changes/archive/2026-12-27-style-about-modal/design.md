# Design

## Context

`renderAboutModal` in `view.go` builds plain text lines, drops all empty lines when the terminal is too short, and cuts each line on the right. The model keeps only the folder's base name (`m.cwd`), which the help bar also uses. GoReleaser stamps `{{.Version}}`, which has no `v`, although the current spec says it does. See `proposal.md` for the motivation.

## Goals / Non-Goals

**Goals:** change only how About presents facts Jutsu already has.

**Non-Goals:** changing the release check, jj version rules, help bar or update controls.

## Screens

Agreed with the user in chat. All good:

```
                   Jutsu

folder    ~/Projects/jutsu/jutsu

jutsu     v0.11.0  ✓
jj        v0.47.1  ✓

docs      https://aliq80.github.io/jutsu/
```

Something needs attention (example):

```
folder    ~/Projects/jutsu/jutsu

jutsu     v0.10.2  update available
jj        v0.46.0  ▲ older than the supported v0.47.1
```

| Part | Colour in `styles.go` |
|---|---|
| Title | mauve, bold (`headerStyle`, unchanged) |
| Labels | `colorBlue` |
| `✓` | `colorGreen` |
| `update available` | `colorPeach` |
| `▲ older/newer than the supported …` | `colorRed` |
| `checking for updates…`, `could not check for updates`, `source build, not checked`, `version not found (supported: …)` | grey (`helpDescStyle`, the help bar's colour for an unknown jj) |
| Path, versions, link | terminal default |

The update details and action follow the docs row, as now.

## Decisions

1. **Full path:** keep it in a new model field beside `m.cwd`, set from the same `os.Getwd()` call. `m.cwd` stays the base name for the help bar. If the folder cannot be read, both show `?`.
2. **`~`:** compare with `os.UserHomeDir()` through `filepath.Rel`, not a text prefix, so `/home/al` does not match `/home/alice`. The home folder itself is `~`. Show the full path if there is no home folder or it is the filesystem root. Use the system's own separator. Like the folder name today, control characters become spaces.
3. **Long paths:** remove whole leading folders until `…` + separator + the rest fits. If the last folder alone is too long, cut its beginning. Alternative: cut the end as other lines do, but that hides the folder you are in. At 80 columns the path has 62 cells: 80 - 8 for the box - 10 for the label.
4. **`v`:** add it on display when the version has no `v` and is a three-part number, with or without a `-` or `+` suffix. `dev` and other text stay as they are. Alternative: change the GoReleaser stamp. Rejected: that also changes the User-Agent and does not help tags without a `v`.
5. **Lined-up marks:** pad both version values to the wider one. When the jj version is not found, there is nothing to pad against.
6. **Meaning without colour:** good is `✓`, a jj mismatch is `▲` plus words, all else is words. `✓` is the plain character Jutsu already uses, not an emoji.

## Risks / Trade-offs

- [Three more lines on short terminals] → By count, an update in progress takes 21 of 24 rows. Shorter terminals drop empty lines first, as today. Tests cover both.
- [A lone `✓` for jj could be read as "latest jj"] → Accepted by the user. The words return on any mismatch.
- [Colour codes inside a row break text searches and width counts] → Measure with the existing ANSI-aware helpers and strip colours in text tests.
