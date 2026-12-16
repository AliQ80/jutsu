## 1. Focus Eligibility

- [x] 1.1 Add a small shared eligibility/normalization path for command-flag focus that identifies non-mandatory indices without changing the underlying flag slice.
- [x] 1.2 Update horizontal and mouse entry plus pane clamping to reject the FLAGS pane when no selectable flag exists and normalize stale mandatory indices when one does.
- [x] 1.3 Update up/down FLAGS navigation and scrolling to wrap only across non-mandatory flags.
- [x] 1.4 Normalize restored composer state so a saved mandatory index cannot leave focus on an inert flag.

## 2. Verification

- [x] 2.1 Add unit coverage for entering a mixed flag list, skipping mandatory flags in both directions, and wrapping among optional flags.
- [x] 2.2 Add synthetic all-mandatory coverage for keyboard entry, mouse entry, and focus clamping.
- [x] 2.3 Add restoration coverage for stale mandatory indices and confirm mandatory rows remain visible, selected, and non-toggleable.
- [x] 2.4 Run `go test ./...`, `go fmt ./...`, and `go vet ./...`.
