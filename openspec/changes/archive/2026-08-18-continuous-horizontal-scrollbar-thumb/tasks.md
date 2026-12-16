## 1. Continuous Horizontal Thumb

- [x] 1.1 Restore the vertical scrollbar thumb glyph to `█`, retaining the `│` track and existing proportional sizing/positioning.
- [x] 1.2 Keep the horizontal scrollbar thumb as `▬`, retaining the `─` track and existing proportional sizing/positioning.

## 2. Verification

- [x] 2.1 Update focused tests to assert the preserved vertical `│`/`█` and horizontal `─`/`▬` indicators, continuity, and unchanged dimensions.
- [x] 2.2 Run `go test ./...` and `go vet ./...`.
