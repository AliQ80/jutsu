# Proposal

## Why

When the help bar does not fit, it wraps onto a second line and makes the screen one row too tall. With the folder name `jutsu` and a jj version other than the supported one, this happens below 104 columns with the basic composer hints and below 141 columns in the busiest case, although the docs promise 80.

## What Changes

- The help bar always takes exactly one line, at every terminal width.
- The jj version text leaves the bar. One status mark stays, at every normal width: a green `●` when jj works with Jutsu, a red `▲` when jj is older or newer than supported, a grey `●` when the version could not be read.
- A jj that differs from the supported version only in its last number (0.46.1 against 0.46.0) counts as working. Today it is yellow.
- A folder name that does not fit is shortened in the middle, such as `jutsu-…-fixes`. If fewer than 7 columns are left for it, it is hidden.
- If the hints alone are too long, they are cut at the right edge with `…`. Their words, order and spacing do not change.
- The `?` pop-up also shows the folder name, whether Jutsu is up to date, and the jj version with its status.

Not included: a Jutsu mark in the bar, changes to the "update available" line, shorter hints, an online check for new jj releases, and moving the supported jj version to 0.47.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `help-bar-presentation`: add the one-line rule and what gives way when space is short.
- `help-bar-shortcuts`: the jj badge becomes a status mark, and the folder name can be shortened or hidden.
- `jj-vcs-compatibility`: what the mark's states mean.
- `about-modal`: add the folder, Jutsu status and jj status.

## Impact

- Code: `view.go` (help bar, badge, About), `commands_exec.go` and `model.go` (keep the result of the existing release check), `styles.go`.
- Tests: help bar, About, release check and the supported-version test.
- No new dependency, network request, key or setting.
