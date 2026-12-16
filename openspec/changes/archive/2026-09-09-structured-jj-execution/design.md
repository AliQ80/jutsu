## Context

The command composer currently derives readable command strings from selected commands, flags, and input widgets. Those strings are used both for UI output and for launching processes. Normal and pty execution invoke `sh -c`, while tmux and herdr type a generated wrapper script into a user shell. See proposal.md and the literal-command-arguments spec for the motivation and observable requirements.

The design must preserve the user shell at the multiplexer boundary because it supplies the configured editor, PATH, SSH agent, and other startup environment. It must also preserve the existing command snapshot and retry flows.

## Goals / Non-Goals

**Goals:**

- Carry a display representation and structured executable arguments together from command composition through every execution path.
- Pass values directly to normal and pty subprocesses.
- Use shell-safe quoting only for arguments embedded in the temporary tmux/herdr wrapper script.
- Keep command-bar, clipboard, output echo, recall, color forcing, remote Git handling, and interactive behavior compatible.
- Test the literal argument boundary for spaces, `$`, quotes, semicolons, and backslashes.

**Non-Goals:**

- Redesigning the command catalog, input widgets, or command display syntax.
- Removing the shell boundary required by tmux/herdr startup-shell behavior.
- Adding a new dependency or changing jj's command semantics.

## Decisions

### Keep display and execution forms separate

Introduce a small invocation value containing the executable/argument slice and the existing short/long display strings. Command snapshots, retry messages, and handoff messages carry the invocation rather than reconstructing execution from display text. Display quoting remains presentation-only; quote characters are never included in the direct argument values.

Alternative considered: parse the existing display string before execution. Rejected because shell-like display quoting is ambiguous and would retain the original injection risk.

### Direct process construction outside multiplexers

Normal execution constructs `exec.Command("jj", args...)`, adding `--color=always` as an argument when required. The pty implementation constructs the same executable and argument slice, and the Windows fallback does likewise through its platform-specific TTY process API.

Alternative considered: keep `sh -c` and escape all inputs. Rejected because direct argv is simpler and removes shell interpretation entirely on these paths.

### Shell-quote only at the mux wrapper boundary

The shared mux layer renders the structured executable and arguments into a temporary script using a POSIX-safe single-quote encoder. Each argument is quoted independently, including empty values if they are ever emitted. The script continues to run inside the user shell, preserving startup environment and existing sentinel/exit-file synchronization.

Alternative considered: serialize arguments to a file and have a shell helper deserialize them. Rejected as extra protocol and lifecycle complexity without benefit for the supported input values.

### Preserve structured invocation through retries and recall

Snapshots and execution result/fallback messages retain the structured invocation plus its display text. Remote Git classification should use invocation structure where practical, while output and modal labels continue using the display command. This prevents retries from reparsing or losing literal values.

## Risks / Trade-offs

- **[Mux shell quoting portability]** → Use conservative POSIX single-quote encoding and test generated scripts with all required metacharacters; retain the existing user-shell boundary.
- **[Cross-platform pty differences]** → Keep platform-specific process setup unchanged apart from executable/argument construction and run the Go test suite on supported build targets where available.
- **[Message/API churn inside the model]** → Use one invocation type at the handoff boundaries rather than adding separate parallel representations at every caller.
- **[Display regressions]** → Preserve the existing display-building functions and add tests asserting display text remains readable while execution args remain unquoted.

## Migration Plan

Implement the invocation representation and update callers in one change. Existing persisted state is not involved, so no data migration is required. If a regression appears, revert the execution-construction changes while retaining no partial compatibility layer.
