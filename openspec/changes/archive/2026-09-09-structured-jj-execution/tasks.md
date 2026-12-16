## 1. Model structured invocations

- [x] 1.1 Add an internal invocation representation containing `jj` executable arguments plus short and long display strings.
- [x] 1.2 Update command construction to emit literal positional and flag arguments separately from display-only quoting.
- [x] 1.3 Update command snapshots, recall, output messages, and command-bar execution so display text remains unchanged while structured args are retained.

## 2. Convert execution paths

- [x] 2.1 Convert normal non-interactive execution to direct `exec.Command` arguments and preserve `--color=always` behavior.
- [x] 2.2 Convert Unix pty execution to direct executable/argument construction without changing terminal forwarding or output capture.
- [x] 2.3 Convert the Windows interactive fallback to the structured invocation while preserving its existing TTY behavior.
- [x] 2.4 Update mux fallback messages and shared wrapper generation to carry structured invocations.
- [x] 2.5 Add a POSIX shell-argument quoting helper for the unavoidable tmux/herdr script boundary and use it for every generated argument.
- [x] 2.6 Verify herdr and tmux launch, wait, transcript, sentinel, exit-status, focus, and cleanup behavior remains unchanged. Herdr live verification passed; tmux live verification was unavailable in this environment.
- [x] 2.7 Preserve remote Git classification, host-key retry, authentication handoff, and command recall using the retained invocation.

## 3. Test literal argument behavior

- [x] 3.1 Add focused command-construction tests for spaces, `$`, quotes, semicolons, and backslashes, asserting each value is one exact argument.
- [x] 3.2 Add shell-quoting tests that execute generated wrapper snippets and verify the reconstructed arguments are unchanged.
- [x] 3.3 Add regression coverage for readable short/long command display, display-only quotes, color injection, and recall/retry preservation.
- [x] 3.4 Run `go fmt ./...`, `go test ./...`, `go vet ./...`, and a build check; run mux-specific tests when a supported mux is available.
