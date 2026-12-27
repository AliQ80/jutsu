# Proposal

## Why

The About pop-up is a dense block of same-coloured text, so its status is slow to read. It repeats the folder name that the help bar already shows, and release builds show the Jutsu version without its `v`.

## What Changes

- Empty lines under the title, under the folder row and above the docs link.
- The link gets a `docs` label on its own row, lined up with the others.
- The labels `folder`, `jutsu`, `jj` and `docs` are blue. The "Jutsu" title stays purple.
- The folder row shows the full path, with `~` for the home folder. A path that does not fit loses its beginning, not its end.
- A Jutsu version number always starts with one `v`. `dev` stays `dev`.
- A green `✓` replaces "up to date" and "works with Jutsu". The two marks line up.
- Every other status keeps its words: orange for an available update, red with `▲` for an older or newer jj, grey for the rest.

Not included: the help bar, the update details and action below the link, keys, and the release build settings.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `about-modal`: layout and labels, the version's `v`, the full folder path, and check marks for good statuses.

## Impact

- Code: `view.go` (About), `model.go` (keep the full path), `styles.go`.
- Tests: `unit_aboutmodal_test.go`, `unit_release_update_test.go`.
- No new dependency, network request, key or setting.
