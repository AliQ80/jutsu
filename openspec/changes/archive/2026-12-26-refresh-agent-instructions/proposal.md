## Why

`AGENTS.md` was last edited on 14 August, before v0.6.0. The app is at v0.10.2, and the file now names functions, styles, tests and layouts that no longer exist. Agents read it before every task, so each wrong line costs time or causes a wrong edit.

## What Changes

- Correct every outdated statement in `AGENTS.md` (listed in `design.md`).
- Remove the manual-test section (`test-jj`), which described early work that is finished. A short note on the automated tests replaces it.
- Add the missing parts briefly: newer features, literal-argument and pop-up rules, the current keys, the OpenSpec and change-folder workflow, the docs site, releases, CI and the target jj version.
- Cut stories about bugs that are already fixed. Shorten the terminal handoff part to its rules, because the code comments hold the reasons.
- Change the title from "CLAUDE.md" to "AGENTS.md" and address all coding agents.
- Correct three code comments: two in `model.go` that point to CLAUDE.md, and one in `tmux_exec.go` that contradicts how the pane is opened.

Not included: app behavior, `docs/AGENTS.md`, the `go fmt` fix in `unit_sortkey_picker_test.go`, regenerated jj descriptions, the `test-jj` folder, archived plans, the skill copies in `.agents/skills`, and the squash and commits of the earlier changes.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

None. This changes contributor instructions and code comments only, so `skip_specs: true` is set in `.openspec.yaml`.

## Impact

- **Files:** `AGENTS.md`, comments in `model.go` and `tmux_exec.go`. `CLAUDE.md` stays as `@AGENTS.md`.
- **App:** no change in behavior, dependencies or commands.
- **Public:** the repo is public, so `AGENTS.md` must contain no personal paths, host names or keys.
