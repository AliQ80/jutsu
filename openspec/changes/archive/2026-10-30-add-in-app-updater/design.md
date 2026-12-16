## Context

See proposal.md for motivation. Release checks already run asynchronously in commands_exec.go, and About renders the recorded version and release URL. Existing release archives cover linux/darwin/windows × amd64/arm64, with a checksums.txt manifest. Both external installers already verify downloads. About currently freezes its backdrop and participates in the modal mutex. This design is required because updates cross UI, filesystem transactions, process lifecycle, and Windows executable locking.

## Goals / Non-Goals

**Goals:** Keep the UI responsive until terminal handoff; make executable replacement recoverable; reuse published release formats and the existing release notice.

**Non-Goals:** Package-manager detection or publishing, automatic background installation, a public update CLI, release signing infrastructure, and serializing transient TUI state. The restart contract covers successful process creation, not proving the new release is free of runtime defects.

## Decisions

### About owns the update action

Offer a visible `u update and restart` binding when a newer version is recorded. Keep version, documentation, and release URLs. Render bounded status text and retry instructions inside About using styles.go styles. Preserve the frozen backdrop and modal mutex. Esc cancels and closes before commit; q cancels and quits before commit. During the short commit/handoff phase both cancellation bindings are disabled and the status explains why. Block updates during running composed commands or handoffs, rather than killing or detaching those processes. A new permanent pane or global shortcut would add UI without improving the existing notice-to-About path.

### Separate preparation from committing

Use a dedicated updater component with injected release/download, filesystem, and process operations for meaningful failure tests. Bubble Tea commands perform work and emit attempt-tagged progress/results; ignore late results from cancelled attempts. State follows:

idle → downloading → verifying → preparing → committing → restarting
                         ↘ error → retry

Before committing, cancellation owns resource cleanup and leaves the destination unchanged. Only one attempt can own a resolved installation path: take a nonblocking OS-backed lock with process-lifetime release, held across helper handoff. Do not rely on a stale-prone lock file alone. Revalidate the target identity before replacing it so a concurrent external replacement is reported rather than overwritten. Use bounded HTTP timeouts, download/extraction size limits, and context cancellation; keep these separate from the existing three-second metadata client.

### Pin assets and verify before extracting

Resolve metadata for the recorded exact release tag in the project's GitHub repository; do not reselect latest mid-attempt. Use runtime OS/architecture to select the existing archive naming convention. Require HTTPS download URLs and HTTPS redirects. Read exactly one checksum entry matching the archive filename, stream SHA-256 verification, and then extract only the expected regular jutsu/jutsu.exe entry. Reject duplicate executable entries, links, traversal paths, missing binaries, and oversized content. Never execute downloaded installer scripts. Use Go standard archive and hashing libraries where possible.

### Download progress uses immutable byte snapshots

Count archive response bytes while reading, using a positive Content-Length as the total when available. Emit an initial snapshot, throttled intermediate snapshots, and a final byte count. The UI renders a bounded bar, percentage, and byte sizes, or an indeterminate marker with bytes received when the total is unknown. Metadata and checksum fetches do not reset the archive bar. Attempt-tagged byte messages can be dropped when the renderer falls behind; phase and completion messages remain ordered. On terminal shutdown, drain queued events while waiting for preparation to stop so a full progress queue cannot block cleanup. Clear the bar when verification begins or the attempt completes.

### Resolve the actual installation and stage beside it

Use the executable path and resolve symlinks; retain the symlink itself. Preflight creation of a private staging directory in the destination directory, allowing same-filesystem replacement and detecting unwritable destinations early. Copy the verified executable there and set Unix executable permissions. Reject nonregular destinations. Keep a recovery copy of the current binary and transaction metadata until replacement and process launch succeed. A failed commit restores the old binary; failed restoration leaves the recovery copy and prints its exact path. No implicit sudo or elevation. Package-manager installs are outside the supported update contract for this phase; documentation identifies this updater as intended for direct binary installations.

### Unix handoff uses terminal restoration and process replacement

After staging succeeds, request orderly Bubble Tea shutdown, restore the terminal, commit through a same-directory atomic rename over the destination, then exec the new binary with the captured arguments and environment from the original working directory. The running old image remains valid until exec. If exec fails, restore the old binary and print an actionable terminal error and relaunch command. Updating while another old instance is running does not upgrade that instance. Prefer this to launching a child TUI while the old input loop still owns the terminal.

### Windows uses a private helper mode in a copy of the current binary

Copy the currently running binary into a private staging directory and launch that copy in a private update-helper mode before terminating the TUI. The helper receives a validated transaction file rather than a shell command; use argument arrays to preserve spaces and literal arguments. The transaction captures target, staged binary, recovery path, original arguments, cwd, and environment. Detect helper mode before ordinary TUI initialization. It validates transaction ownership/paths, opens a handle to the original process, acknowledges readiness, and waits for that process to exit. If helper startup fails, keep the app open and unchanged. The parent only exits after readiness and terminal restoration. Keep the installation lock owned throughout the transfer.

After exit, the helper replaces the binary with bounded retries for transient Windows locks, launches the new app attached to the same console, reports launch status, and rolls back on replacement or launch failure. Errors are printed in the restored terminal, including recovery instructions. Helper/transaction resources are cleaned on completion; a helper executable that cannot delete itself is cleaned on a later app startup using validated updater-owned paths only. This avoids requiring PowerShell or installing a persistent updater service.

## Risks / Trade-offs

- Checksums and downloads share GitHub trust → detect corruption and mismatches; independent publisher authentication remains deferred.
- Windows antivirus or other running instances can retain locks → bounded retries, recovery copy, and explicit close/retry guidance.
- Power loss can interrupt replacement or cleanup → stage first, retain recovery metadata/copy, and identify incomplete transactions on startup without automatically continuing an unrequested installation.
- Successfully launched releases can still crash later → no claim of runtime health rollback; manual reinstall of a prior release remains available.
- Restart discards composer/viewport state → label the action Update and restart; preserve cwd, arguments, and environment.
- Existing dev builds can display a tag fallback → update eligibility uses the current comparable-version policy; no new automatic installation occurs.
- Platform lifecycle behavior cannot be established by cross-compilation → require native Windows and Unix integration verification before shipping.

## Migration Plan

Ship through the existing release workflow without changing archive names or installer contracts. Older installations upgrade once through their existing installer to gain this feature. No user configuration migration is needed. Validate download failures, cancellation, replacement rollback, Windows helper failure, and terminal input restoration before release. If defects appear, users can reinstall a previous exact tag using the existing installers; do not publish or tag as part of implementation without explicit approval.
