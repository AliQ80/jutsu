## 1. Normalize help-bar ordering

- [x] 1.1 Update the per-focus help-hint lists in `view.go` to follow the specified semantic order for composer, output, docs, command-bar, and inputs contexts.
- [x] 1.2 Add `q quit` to the docs-pane hints while preserving the existing input-pane exception.
- [x] 1.3 Reorder conditional contextual hints so they appear after the separator as `i inputs`, `r recall`, `spc toggle`.

## 2. Add ordering coverage

- [x] 2.1 Extend `unit_helpbar_test.go` with a narrow assertion helper that verifies ordered hint labels without depending on ANSI styling or spacing.
- [x] 2.2 Add exact-order tests for each main focus context, including the docs quit hint and the inputs quit omission.
- [x] 2.3 Add coverage for the contextual-hint sequence and separator placement when all contextual hints are available.

## 3. Verify

- [x] 3.1 Format the changed Go files.
- [x] 3.2 Run `go test ./...` and confirm the complete help-bar test suite passes.
