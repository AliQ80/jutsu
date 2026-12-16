## 1. Clipboard result handling

- [x] 1.1 Define distinct clipboard success and failure messages while preserving the existing asynchronous Bubble Tea command flow.
- [x] 1.2 Capture clipboard process errors and update the model so success feedback is emitted only for successful operations.
- [x] 1.3 Add a concise failure indication that does not leave a stale green copy indicator visible.
- [x] 1.4 Publish clipboard content with the explicit `text/plain;charset=utf-8` MIME type.

## 2. Documentation copy payload

- [x] 2.1 Extract plain documentation text from the selected command, subcommand, or flag data without Lip Gloss styling or viewport decorations.
- [x] 2.2 Route docs-pane copy through the plain-text payload while preserving the current copy shortcut and full-document semantics.
- [x] 2.3 Confirm output copy continues to strip ANSI sequences and command-bar copy continues to use the existing composed command representation.

## 3. Verification

- [x] 3.1 Add unit tests covering representative docs payloads, including headings, usage, arguments, and options.
- [x] 3.2 Add unit tests covering successful and failed clipboard result handling without requiring a live Wayland session.
- [x] 3.3 Run `go test ./...` and verify the existing copy paths and model tests remain green.
- [x] 3.4 Add coverage confirming the clipboard command requests the explicit plain-text MIME type, using a controllable command boundary rather than a live desktop clipboard.
