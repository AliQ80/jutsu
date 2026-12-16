## 1. Inspect and update layout boundaries

- [x] 1.1 Confirm the existing pane-row calculations and identify the docs height after placing inputs above docs.
- [x] 1.2 Update the normal left-column rendering order to Composer → Inputs → Docs without changing focus or input behavior.
- [x] 1.3 Ensure viewport sizing uses the reordered docs height and preserves existing input field sizing.

## 2. Verify behavior

- [x] 2.1 Add or update focused layout tests for commands with active inputs and commands without inputs.
- [x] 2.2 Verify input editing, field navigation, required-input validation, docs scrolling, and docs enlargement.
- [x] 2.3 Run `go test ./...` and `go vet ./...`.
