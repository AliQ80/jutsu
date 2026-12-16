## 1. Capture and render the About modal state

- [x] 1.1 Capture the existing deep-copied backdrop snapshot when `?` opens the About modal, without changing the existing modal mutex or input-pane guard.
- [x] 1.2 Clear the About modal backdrop snapshot when `esc` closes the modal so the live frame is rendered afterward.
- [x] 1.3 Replace the repository link in the About modal with `https://aliq80.github.io/jutsu/` and size the modal's title/content alignment for the longer URL.

## 2. Add regression coverage

- [x] 2.1 Extend About modal tests to verify the documentation URL, version rendering, and existing open/close behavior.
- [x] 2.2 Add a backdrop immutability test that opens the About modal, mutates representative live state, verifies the modal still renders the original frame, then verifies closing releases the snapshot.

## 3. Verify the change

- [x] 3.1 Run `go test ./...` and confirm the About modal and backdrop regression tests pass.
- [x] 3.2 Run `openspec validate --change "fix-about-modal-backdrop-and-docs-link" --strict` and resolve any specification or artifact-format errors.
