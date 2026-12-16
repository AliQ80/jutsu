## 1. Keyboard routing

- [x] 1.1 Update top-level key handling so `r` invokes the existing last-command restore operation from composer, output, docs, and command-bar panes.
- [x] 1.2 Ensure input-pane focus continues to route `r` to the active text input.
- [x] 1.3 Close enlarged output/docs views before restoring the saved composer state.
- [x] 1.4 Preserve modal and picker precedence so their text/navigation handling is unaffected.

## 2. Contextual help

- [x] 2.1 Expand the recall hint condition to match all eligible non-input panes when a saved command exists.
- [x] 2.2 Keep the hint hidden in the input pane and when no command is available.

## 3. Verification

- [x] 3.1 Add or update model tests covering recall from output, docs, and command-bar focus.
- [x] 3.2 Add regression tests covering recall from enlarged output and enlarged docs, including closure of the enlarged view.
- [x] 3.3 Add or update tests confirming `r` remains input text in the input pane.
- [x] 3.4 Add or update help-bar tests for eligible panes, input focus, and no saved command.
- [x] 3.5 Run `go test ./...` and `go vet ./...`.
