## 1. Update preparation

- [x] 1.1 Add updater state and attempt lifecycle with cancellation, tagged progress messages, and injectable network/filesystem/process boundaries.
- [x] 1.2 Resolve exact-tag release assets for all six OS/architecture combinations; implement bounded HTTPS downloads and checksum verification.
- [x] 1.3 Implement bounded extraction of only the expected regular executable; reject duplicate entries, links, traversal paths, and missing binaries.
- [x] 1.4 Add fixture-backed tests for platform selection, pinned release behavior, network failures, malformed/duplicate checksum entries, mismatches, hostile archives, size limits, and cancellation.

## 2. Installation and restart

- [x] 2.1 Resolve executable and symlinks, preflight destination writes, stage beside the target, and acquire a process-lifetime installation lock with target identity revalidation.
- [x] 2.2 Implement recovery copy/transaction management, rollback on replacement or launch failure, and safe startup detection/cleanup of incomplete updater transactions.
- [x] 2.3 Implement Linux/macOS terminal-restored atomic replacement and exec restart preserving cwd, arguments, environment, and executable permissions.
- [x] 2.4 Implement private Windows helper dispatch, protected transaction data, parent-process handle and readiness handshake, and continuous lock ownership through handoff.
- [x] 2.5 Implement Windows exit wait, bounded replacement retries, console-attached restart, rollback/error reporting, and deferred helper cleanup.
- [x] 2.6 Test custom paths, spaces/literal arguments, symlink preservation, unwritable destinations, concurrent attempts, interrupted transactions, replacement failure, launch failure, and recovery failure.

## 3. About integration

- [x] 3.1 Add the visible update action and keyboard binding to About only for detected newer releases, retaining existing metadata and release links.
- [x] 3.2 Wire asynchronous progress, errors/retry, running-command guards, cancellation before commit, and disabled cancellation during commit.
- [x] 3.3 Connect orderly TUI shutdown and terminal restoration to platform-specific commit/restart; ensure helper startup failure leaves the current app usable.
- [x] 3.4 Verify modal mutex, frozen backdrop, focus restoration, narrow layout, repeated activation, stale result handling, Esc/q semantics, and absence of installation without explicit activation.

## 4. Platform validation and documentation

- [x] 4.1 Document in-app updates for direct binary installations, cancellation, restart state loss, permission failures, and recovery with the existing version-pinned installers; keep package managers deferred.
- [x] 4.2 Run go fmt, go vet, and go test; compile all six release targets without publishing.
- [ ] 4.3 Exercise fixture releases in native Linux and macOS terminals, checking success, rollback, same cwd/arguments/environment, and first-keystroke input after restart.
- [ ] 4.4 Exercise fixture releases on native Windows, checking parent exit ordering, helper readiness failure, locked executables, rollback, custom paths, console ownership, and cleanup.

## 5. Download progress follow-up

- [x] 5.1 Report bounded archive byte progress and render a responsive About progress bar with percentage/size or an unknown-length indicator.
- [x] 5.2 Verify known/unknown response lengths, intermediate progress, narrow modal bounds, stale events, and cancellation/shutdown with a saturated progress queue.

## Validation notes

- Linux: the full Go suite and race detector pass, including HTTPS release fixtures, a real failing exec with restoration, and a pseudo-terminal About → update → exec → first-key quit cycle. The terminal fixture preserves cwd, literal arguments, environment, executable permissions, and cleans completed staging.
- `go vet ./...` passes. All six release binaries compile; the Windows test binary also cross-compiles.
- Task 4.3 remains open for native macOS terminal verification. Its Linux portion is covered by the automated fixture above.
- Task 4.4 remains open: this environment provides no native Windows runtime. Cross-compilation does not verify Windows locking, helper handoff, or console behavior.
