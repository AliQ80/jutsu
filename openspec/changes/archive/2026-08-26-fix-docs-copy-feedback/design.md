## Context

The three copy shortcuts converge on one asynchronous clipboard command. The command previously discarded process errors and always emitted success; additionally, the Wayland clipboard backend inferred a generic `application/octet-stream` MIME type for copied data. Paste clients requesting `text/plain` could therefore ignore the clipboard despite a successful command exit. The docs path also originally derived its payload from rendered docs content. See proposal.md and the clipboard-copy-feedback specification for the desired behavior.

## Goals / Non-Goals

**Goals:**

- Centralize clipboard result handling so every copy source receives identical success/failure semantics.
- Produce docs copy text from the documentation model in a plain-text form, independent of terminal rendering.
- Preserve current shortcuts and command/output copy behavior.
- Make failure behavior testable without requiring a live desktop clipboard in unit tests.
- Publish every copied payload as `text/plain;charset=utf-8` for compatible paste negotiation.

**Non-Goals:**

- Supporting additional clipboard protocols or desktop environments beyond the existing backend.
- Changing the visible documentation layout or command composition.
- Adding clipboard persistence, history, or a new user-facing copy workflow.

## Decisions

1. **Return success only after the clipboard process succeeds.** Capture the process error and emit a success message only for a zero exit status. This fixes the current false-positive feedback at the shared boundary. Alternatives considered: leaving the unconditional message (rejected because it hides the root failure) or verifying by reading the clipboard back (rejected because it adds a second protocol operation and can interfere with clipboard ownership).

2. **Represent copy failures with an explicit message handled by the model.** Keep the asynchronous Bubble Tea command pattern, but distinguish failure from success so the UI can clear or replace the copy flash with an error indication. Alternatives considered: logging only (rejected because the user needs immediate feedback) and panicking (rejected for a user-triggered desktop integration failure).

3. **Build docs clipboard text separately from rendered docs content.** Reuse the same selected command/subcommand/flag data and documentation ordering, but omit Lip Gloss styling and viewport decorations before invoking the clipboard command. Alternatives considered: stripping ANSI from the rendered string (rejected as fragile because rendering and wrapping concerns are mixed) and copying the viewport's visible output (rejected because scrolling should not change the copied document).

4. **Test the pure payload and result classification separately from the external command.** Add unit coverage for docs text normalization and model handling of success/failure messages; use a small injectable or controllable command boundary for clipboard-process tests. This avoids flaky dependence on Wayland availability while still verifying error propagation.

5. **Declare the clipboard MIME type explicitly.** Invoke the existing Wayland clipboard backend with `text/plain;charset=utf-8` rather than relying on content inference. This is the smallest compatible fix for paste clients that reject the previously advertised `application/octet-stream`; alternatives such as clipboard readback are rejected because they add a second operation and do not fix MIME negotiation.

## Risks / Trade-offs

- [Clipboard backend remains unavailable] → report the backend error instead of claiming success; do not add a new dependency in this change.
- [A paste client requests a different text variant] → use the standard UTF-8 plain-text MIME type and preserve the existing text payload; additional formats remain out of scope.
- [Plain-text docs diverge from rendered docs] → derive both from shared documentation data and add representative tests for headings, usage, arguments, and options.
- [Large documentation payloads remain inconvenient] → preserve the existing full-document copy behavior; consider size limits only if real failures show that as the cause.
- [Existing copy feedback timing changes on failure] → keep the current success flash timing and use a bounded error indication consistent with the app's existing feedback patterns.
