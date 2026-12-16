## 1. Release Discovery

- [x] 1.1 Add an asynchronous, timeout-bounded GitHub latest-release lookup that returns the release tag and URL without disrupting startup on failure.
- [x] 1.2 Add stable-version parsing and comparison for the running Jutsu version and fetched release tag, including no-notification paths for dev, malformed, equal, and older versions.
- [x] 1.3 Start the release lookup with the existing initialization commands and retain a detected newer release in the model for the session.

## 2. Update Presentation

- [x] 2.1 Render a persistent update status row above the help bar only when a newer release is available, accounting for its height in normal and enlarged frame layouts.
- [x] 2.2 Select full, compact, or omitted update text by terminal width before fixed-width rendering so the row and help bar never wrap, overlap, or lose existing content.
- [x] 2.3 Extend the About modal to show the detected release version and GitHub release URL while preserving its existing no-update presentation.

## 3. Verification

- [x] 3.1 Add focused tests for version comparison, GitHub lookup error handling, and startup update-state handling.
- [x] 3.2 Add rendering tests for full, compact, omitted, and absent update rows, including preservation of help-bar hints and badges.
- [x] 3.3 Add About-modal tests for visible update details and the unchanged no-update case.
- [x] 3.4 Run `go test ./...`, `go vet ./...`, and `go build -o jutsu .`.
