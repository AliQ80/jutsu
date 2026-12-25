## 1. Correct and trim

- [x] 1.1 Change the title and introduction, and make `gh_grep` optional. Verify that the two rules on Git and on commit approval are unchanged.
- [x] 1.2 Apply every row of the Corrections table in `design.md`, checking each against the code. Verify that a search of `AGENTS.md` finds none of: `buildCommandString`, `flagSelectedStyle`, `test-jj`, `ROADMAP`, `live_mux_test`, `6-pane`, "black strip".
- [x] 1.3 Shorten the fragile points and the handoff part to rules, without line numbers. Verify each old constraint against the new text: kept as a rule, or dropped because it is fixed.

## 2. Add what is missing

- [x] 2.1 Add the items under Additions in `design.md`, briefly. Verify each key against its handler and each workflow statement against `.github/workflows/`.
- [x] 2.2 Add the rule that a change which makes a statement in `AGENTS.md` untrue updates it in the same change.

## 3. Correct the code comments

- [x] 3.1 In `model.go`, point the two CLAUDE.md comments (`docsContentDims`, `layoutViewports`) to AGENTS.md. Verify that the section they name still exists.
- [x] 3.2 In `tmux_exec.go`, correct the `openTmuxTerminal` comment: the pane opens empty and the script is typed in afterwards. Verify that only comment lines changed in Go files.

## 4. Final checks

- [x] 4.1 Verify that every file, function, style and test named in `AGENTS.md` exists in the repo.
- [x] 4.2 Verify that `AGENTS.md` is shorter than 122 lines and has no personal paths, host names or keys.
- [x] 4.3 In a scratch copy, run `go vet ./...` and `go test ./...`. Both pass.
