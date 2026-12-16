## 1. Shared Style Change

- [x] 1.1 Remove the explicit Catppuccin Base background from the shared modal presentation while preserving its border, padding, and foreground styling.
- [x] 1.2 Confirm the About, authentication, and SSH host-key modal render paths all continue using the shared presentation without introducing modal-specific replacements.

## 2. Verification

- [x] 2.1 Add or update focused rendering coverage to verify shared-style modals no longer emit the fixed background while retaining their content and border output.
- [x] 2.2 Run `go test ./...` and manually open the About modal in a terminal with a non-default background to confirm it inherits the terminal background.
