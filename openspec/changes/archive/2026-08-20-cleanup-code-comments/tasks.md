## 1. Trim `unit_modalbackdrop_test.go` (95 → ~45 comments)

- [x] 1.1 Apply the bucket rule to every test-header block: compress to one line holding only the *why* (hazard / regression / "differs from obvious test because…"), or delete where the test name is the whole story.
- [x] 1.2 Leave all inline intent comments untouched (magic numbers, past-bug hazards, preconditions, e.g. "Before the deep-copy fix, categories/Commands/Flags all shared their backing arrays…").
- [x] 1.3 Leave the helper godoc (if any) untouched.
- [x] 1.4 Verify file still compiles: `go vet ./...`.

## 2. Trim `unit_aboutmodal_test.go` (40 → ~20 comments)

- [x] 2.1 Apply the bucket rule to every test-header block (compress or delete per the "why-only" test).
- [x] 2.2 Preserve inline intent comments (e.g. "Bubble Tea encodes Quit as a typed nil…", "The URL line must be the widest line in the box…").
- [x] 2.3 Preserve the `withJutsuVersion` helper godoc.
- [x] 2.4 Verify: `go vet ./...`.

## 3. Trim `unit_globalflags_test.go` (18 → ~10 comments)

- [x] 3.1 Apply the bucket rule to every test-header block.
- [x] 3.2 Preserve the `selectGlobalFlag` helper godoc.
- [x] 3.3 Preserve inline intent (e.g. "paneH such that contentHeight (paneH-4) is roomy", "A pane with contentHeight == 2 can pin at most 1 row…").
- [x] 3.4 Verify: `go vet ./...`.

## 4. Trim `unit_z_mux_integration_test.go` (18 → ~8 comments)

- [x] 4.1 Apply the bucket rule to every test-header block.
- [x] 4.2 Preserve any inline intent comments.
- [x] 4.3 Verify: `go vet ./...`.

## 5. Leave lean files untouched (verification only)

- [x] 5.1 Confirm no edits to the 15 files already at ≤15% ratio (`unit_remote_git_test.go`, `unit_wordwrap_test.go`, `unit_model_interactive_test.go`, `unit_mux_exec_test.go`, `unit_flagforms_test.go`, `unit_pty_exec_test.go`, `unit_outputpan_test.go`, `unit_helpbar_test.go`, `unit_catalog_delta_test.go`, `unit_flagfocus_test.go`, `unit_inputkey_test.go`, `unit_herdr_exec_test.go`, `unit_panerows_test.go`, `unit_modalstyle_test.go`, `unit_catalog_v0440_test.go`).

## 6. Final verification

- [x] 6.1 Run `go test ./...` — all tests pass unchanged.
- [x] 6.2 Run `go vet ./...` — clean.
- [x] 6.3 Report before/after comment-line count across `unit_*.go` as a sanity metric (target: ~316 → ~200, top-4 files to ~9–13% ratio). Not a pass/fail gate.
- [x] 6.4 Confirm no production code (`model.go`, `view.go`, `jj_commands.go`, `styles.go`, `*_exec.go`, `main.go`) was modified.
