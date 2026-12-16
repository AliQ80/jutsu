## 1. Output Pan Bounds

- [x] 1.1 Add ANSI-aware terminal-cell width measurement for output lines and derive the maximum horizontal offset from the current viewport width.
- [x] 1.2 Clamp and reapply the output horizontal offset after pan input, output replacement, viewport layout changes, terminal resizing, and enlarged-pane changes.

## 2. Horizontal Overflow Indicator

- [x] 2.1 Add a horizontal scrollbar renderer using the existing track and thumb styling conventions.
- [x] 2.2 Update output-pane layout to reserve and render the bottom indicator row only for horizontal overflow, including the joint layout with the vertical scrollbar.

## 3. Verification

- [x] 3.1 Add unit tests covering ANSI-styled and wide-character output width, right-pan bounds, and offset reclamping.
- [x] 3.2 Add rendering tests for no overflow, horizontal-only overflow, and two-axis overflow.
- [x] 3.3 Run `go test ./...` and `go vet ./...`.
