## 1. Symmetric Help Bar Layout

- [x] 1.1 Add one-column right padding to the existing help-bar style while preserving its one-column left padding and terminal-background inheritance.
- [x] 1.2 Update the help bar’s available-width calculation to reserve both padding columns while keeping the complete rendered bar within the requested width.

## 2. Verification

- [x] 2.1 Extend focused help-bar rendering coverage to verify equal left/right margins, preserved key-chip styling, right-side badge alignment, and overall width.
- [x] 2.2 Run `go test ./...` and manually inspect the help bar at standard and narrow terminal widths.
