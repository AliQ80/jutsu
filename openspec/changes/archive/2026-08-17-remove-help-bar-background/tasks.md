## 1. Help Bar Style

- [x] 1.1 Remove the explicit Mantle background from the help bar’s row-level style while preserving its width, left padding, and layout behavior.
- [x] 1.2 Confirm help-key chips retain their existing background, foreground, spacing, and emphasis styling.

## 2. Verification

- [x] 2.1 Add focused rendering coverage proving the row-level Mantle background is absent while help content and key-chip styling remain present.
- [x] 2.2 Run `go test ./...` and manually inspect the help bar in a terminal with a non-default background, including its left padding and right-side alignment.
