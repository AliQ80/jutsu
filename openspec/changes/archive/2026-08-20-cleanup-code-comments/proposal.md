## Why

The `unit_*.go` test files carry 316 comment lines across 19 files, but the comment-to-code ratio is wildly uneven and most of the weight is spent restating what the test name already says. Four files (`unit_z_mux_integration_test.go` 29%, `unit_aboutmodal_test.go` 20.7%, `unit_modalbackdrop_test.go` 19.7%, `unit_globalflags_test.go` 20.5%) hold the bulk of the bloat as multi-line header blocks that paraphrase the `func TestX…` name below them. The comments that actually carry information the code does not — helper godoc, inline intent explaining magic numbers and past-bug hazards — are scattered and under threat of being lost in a sweep. Trimming now, with a written rule, keeps the load-bearing comments and cuts the restatement.

## What Changes

- Compress multi-line test-header comment blocks in `unit_*.go` files to a single line holding only the *why* (the hazard, the regression, the "this differs from the obvious test because…"), or delete entirely where the test name is the whole story.
- Preserve all inline intent comments that explain magic numbers, preconditions, past-bug hazards, or non-obvious assertion semantics.
- Preserve all helper godoc comments (`findCommand`, `syntheticModel`, `helpBarHints`, `tabDiffLines`, etc.) — these are reused across test files.
- Leave the lean files (0–5% ratio: `unit_remote_git_test.go`, `unit_wordwrap_test.go`, `unit_model_interactive_test.go`, etc.) untouched.
- No production code (`model.go`, `view.go`, `jj_commands.go`, etc.) is in scope. No behavior, no test logic, no assertion changes — comment text only.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

None — this is a pure comment refactor with no spec-level behavior change. `skip_specs: true` is set in `.openspec.yaml`.

## Impact

- **Affected code**: the 19 `unit_*_test.go` files; concentrated in the 4 high-ratio files (`unit_modalbackdrop_test.go`, `unit_aboutmodal_test.go`, `unit_globalflags_test.go`, `unit_z_mux_integration_test.go`).
- **No behavior change**: tests still compile and pass identically; `go test ./...` is the verification gate.
- **No dependencies, APIs, or systems affected.**
- **Expected reduction**: total comment lines across unit files fall from ~316 to ~200 (≈⅓ fewer), with the top-4 files dropping to roughly 9–13% comment-to-code ratio.
