## 1. Key Routing

- [x] 1.1 Update lowercase `o` handling so enlarged output returns to the normal output pane while retaining output focus.
- [x] 1.2 Update lowercase `d` handling so enlarged docs returns to the normal docs pane while retaining docs focus and refreshing layout/content.
- [x] 1.3 Preserve uppercase `O` and `D` transitions to the previously active composer pane.

## 2. Verification

- [x] 2.1 Add unit coverage for lowercase and uppercase exits from enlarged output and docs views.
- [x] 2.2 Add regression coverage confirming normal `o` and `d` shortcuts still focus their normal panes.
- [x] 2.3 Run `go test ./...` and confirm the enlarged-pane navigation scenarios pass.
