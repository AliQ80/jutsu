# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Agent Workflow Rules

- This is a Jujutsu-managed repository. Use `jj` and the `jj` skill for repository state and history operations whenever possible. Do not use Git to mutate repository state or history; read-only Git inspection is permitted when needed for interoperability or diagnostics.
- Never commit or push changes, using either `jj` or Git, without explicit approval in the current user request. A request to edit or implement code does not imply approval to commit or publish it.
- Prefer `codegraph` for code discovery and structural searches whenever applicable. Use direct file reads/searches for exact known files, literals, configuration, non-code documents, or when the MCP results are insufficient.
- If you are unsure how to do something, use `gh_grep` to search code examples from GitHub.

## Commands

```bash
go run .              # Run in development
go build -o jutsu .  # Build binary
go fmt ./...          # Format code
go vet ./...          # Lint
go test ./...          # Run unit tests (wordWrap, etc.)
```

## Tools

```bash
go run tools/gen-descriptions/main.go  # Re-parse `jj --help` to update descriptions/args in jj_commands.go
```

Re-run whenever jj updates its CLI or after adding new commands to `jj_commands.go`.

`wordwrap_test.go` covers `wordWrap()`; `model_interactive_test.go` covers `isInteractiveInvocation()`. `buildCommandString()`, `flagsConflict()`, `isConflicted()`, and navigation logic in `model.go` are the next-most-testable units if expanding coverage.

## Testing

Manual test suite lives at `../test-jj/` (one level up from this repo).

- `test-jj/README.md` — index of all 204 tests across 8 categories
- `test-jj/01-basics/` — VIEW, CHANGE, UNDO, ADVANCED, INTERACTIVE tests (fake Go project, 6 commits)
- `test-jj/02-rewrite/` — REWRITE tests (branchy DAG with 5 commits)
- `test-jj/03-conflicts/` — conflict resolution tests (real merge conflict in data.json)
- `test-jj/04-remote/` — SYNC tests (colocated jj+git repo with GitHub remote)

Workflow: user runs tests manually through the Jutsu TUI, notes failures, and returns to ask for fixes. When the user says "errors in the tests", they mean failures found during a test-jj run.

## Architecture

Jutsu is a Bubble Tea v2 TUI — a 6-pane command composer for the `jj` VCS CLI.

**Import paths use `charm.land/*` (not `github.com/charmbracelet/*`)** — this is Bubble Tea v2's module path.

### Data flow

```
jj_commands.go  →  model.go (state)  →  view.go (render)
                       ↑  ↓
                 commands_exec.go (async exec via tea.Cmd)
```

- `jj_commands.go` — static command database (categories → commands → subcommands → flags). **Add new jj commands here.**
- `model.go` — `mainModel` struct + `Init()` / `Update()`. Key routing dispatches to `handleComposerKeys()` (panes 0–3), `handleOutputKeys()` (pane 4), or `handleCmdBarKeys()` (pane 5). `buildCommandString()` recomputes the composed command after every state change.
- `view.go` — pure render functions using lipgloss. **Edit layout here.**
- `styles.go` — all lipgloss style definitions (Catppuccin Mocha palette). **No inline styles elsewhere.**
- `commands_exec.go` — wraps `os/exec` in a `tea.Cmd`; returns `execResultMsg` which `Update()` handles to populate the viewport.

### Focus / pane system

Panes 0–3 are the left composer (Categories → Commands → Subcommands → Flags). Pane 4 is the output viewport. Pane 5 is the command bar. `Tab` enters the command bar from any pane. `Esc` exits the current pane (command bar, output, or input) back to the last composer pane. `o` jumps to the output pane. `h`/`l` moves within composer panes 0–3. `q` quits from all panes except the input pane.

### Known fragile points

- Viewport scroll in pane 4 has no bounds clamping — can scroll past content.
- `buildCommandString()` always appends flags at the end; some `jj` flags are positional.
- **`refreshDocs()` / `setDocsContent()` split**: docs content must be fetched before a focus or width change and re-wrapped after `layoutViewports()`, or the docs pane renders text wrapped at the stale (pre-change) width — same "measure before you render" trap as the fixed-size-box issue below. `refreshDocs()` re-fetches and re-wraps; `setDocsContent()` only re-wraps already-fetched content, for callers (like the enlarge-pane toggle) that must capture content before a focus switch and apply it after the layout resize.
- **Help bar black strip**: the right side of the help bar (after the last key hint) shows the terminal's default background instead of `colorMantle`. Root cause: Bubble Tea's renderer strips trailing background-colored spaces, so `helpBarStyle.Width(width)` padding doesn't reach the terminal edge. The right fix is to append `\x1b[48;2;24;24;37m\x1b[K\x1b[0m` (set mantle bg + Erase-to-EOL) after the rendered bar, but this was left for later.
- **`lipgloss.Style.Render` word-wraps, never clips**: any style with `.Width()` set runs its content through `Wrap()` (word-wrap at `charm.land/lipgloss/v2@v2.0.4/style.go:411-415`) before rendering — it does not truncate. `.Height()` doesn't clip overflow lines either. So any fixed-size box (`renderInputPanes`, `renderCommandBar`, `renderPane`'s title box) that lets its content exceed the configured width will grow by however many lines got wrapped, pushing everything joined below it (in the worst case, the help bar) down or off-screen. Three instances of this were hit and fixed: input field width (was hard-coded to 40, now sized in `layoutViewports()`), the command bar's fixed blank-line padding (now recalculated in `renderCommandBar` based on actual wrapped line count), and `catPaneW` (was too narrow for "CATEGORIES" + its scroll-arrow decoration). When adding new fixed-size boxes, either guarantee content can never exceed the configured width, or pre-measure/pre-wrap like `renderCommandBar` does before deciding layout.
- **`bubbles/v2@v2.1.0` textinput off-by-one**: `handleOverflow()`'s left-scroll branch (`textinput.go:372-377`, the `m.pos < m.offset` case) has `if w <= m.Width()+1 { i++ }` where it should be `m.Width()`, letting the visible slice render 1 column wider than `Width()` when the cursor arrows back past the window edge. Combined with the word-wrap-not-clip behavior above, that 1 extra column used to push the last word onto a wrapped second line and grow the input box. Worked around in `layoutViewports()` (`model.go`) by reserving 1 extra column of margin (`avail - 1`) when sizing each input field — remove the `-1` if/when bubbles fixes the upstream off-by-one. The sibling branch (`pos >= offsetRight`, used when typing/scrolling forward) has no such bug.

### Mandatory flags

`Flag.Mandatory = true` means the flag is always selected and cannot be toggled off (currently: `--range` on `bisect run`). These are pre-initialised in `newModel()` via `initMandatoryFlagInputs()`. The view renders them with `flagMandatoryStyle` (sapphire) instead of `flagSelectedStyle` (peach). `-m` on `describe`/`commit` used to be mandatory; it was lifted when the TTY handoff landed — omitting it now opens `$EDITOR`.

### Conflicting flags

`Flag.ConflictingFlags []string` holds the `Value` strings of flags that cannot be selected at the same time as this flag (e.g. `--colocate` lists `[]string{"--no-colocate", "--git-repo"}`). Declaration is bilateral by convention — both sides list each other — but `flagsConflict(a, b Flag) bool` in `model.go` checks both directions, so one-sided declarations also work. `toggleFlag()` calls `flagsConflict` after selecting a flag and auto-deselects any blocker (clearing its input if it had one). `isConflicted(f Flag, flags []Flag) bool` is the read-only counterpart used by the view. Conflicted flags render with a `[-]` marker; `flagConflictedStyle` (maroon fg, no bg) when not focused, `flagConflictedFocusedStyle` (maroon bg + crust fg) when the cursor is on them. Selecting a conflicted flag auto-deselects the blocker — it does not need to be manually deselected first.

### Validation flash

`m.validationFlash` triggers a 400 ms red border on the inputs pane when the user tries to navigate to the command bar with a selected `RequiresInput` flag that has no value. Checked in `handleComposerKeys`, `handleCmdBarKeys`, and `handleInputKeys`.

### Dynamic layout

`getLayoutWidths()` and `renderLeftPane()` have 4 cases based on `hasSubCmds` × `hasFlags`. Commands with no flags omit the FLAGS pane; commands with no subcommands omit the SUB-CMDS pane. Check both functions together when editing layout.

### Interactive commands (TTY handoff)

Commands that open an editor, diff picker, or merge tool run on a real pty (`pty_exec.go`, `!windows`; `pty_exec_windows.go` falls back to plain `tea.ExecProcess` since `creack/pty` has no real Windows support). Jutsu suspends via `tea.Exec` (a custom `ptyExecCommand` implementing bubbletea's `ExecCommand` interface, not `tea.ExecProcess`), the subprocess gets a pty as its controlling terminal, and its output is teed into a bounded (64KB) buffer while still being forwarded live to the real terminal. After the subprocess exits, `capturedTrailingOutput()` scans that buffer for the last `\x1b[?1049l` ("exit alternate screen") marker and shows everything after it — jj's plain-text summary (e.g. "Rebased N descendant commits") — in the output pane. No marker found → falls back to the canned `✓`/error line, same as before this existed. The pieces: `Interactive bool` markers on `Command`/`SubCommand`/`Flag` in `jj_commands.go` (survive gen-descriptions, which only rewrites `Description` literals), the `isInteractiveInvocation()` predicate in `model.go` (static markers + interactive-unless cases like `describe` without `-m`, `squash` without `-m`/`--use-destination-message`/`-k`, or `resolve` without `--list`; tested in `model_interactive_test.go`), and `executeInteractive()` in `pty_exec.go`/`pty_exec_windows.go` (no `--color=always` injection — the subprocess owns a real TTY). When adding a new interactive command, set the marker; only add a predicate case if interactivity depends on the *absence* of an input. See `ROADMAP.md` for remaining deferred items (`--tool` flags, `bisect run` streaming).

### Handoffs inside a multiplexer (herdr, tmux)

`executeHandoff()` in `mux_exec.go` is what the two call sites in `model.go` actually invoke; it prefers a sibling terminal in whatever multiplexer we're inside and only falls back to `executeInteractive()` (the pty path above) outside one. Inside a multiplexer **nothing suspends** — Jutsu keeps rendering while the subprocess gets a real tty of its own: credential prompts (`plain == true`) get a split pane below Jutsu (~30%), editors/pickers get a new full-size tab/window.

Six shared steps live in `executeInMux()` — open a terminal, run a wrapper script in it, wait for the script to report completion, scrape the transcript, hand focus back, tear it down. The two backends fill in what is their own CLI's business via the `mux`/`muxTerm` func-structs: `herdr_exec.go` and `tmux_exec.go`. `currentMux()` picks one, **tmux winning when both are set** (with tmux inside a herdr pane, tmux is what owns Jutsu's terminal, so its split lands adjacent; herdr's would split the pane *containing* tmux).

| step | herdr | tmux |
|---|---|---|
| open + run | `pane split`/`tab create`, then `pane run` | `split-window`/`new-window` **with no command**, then `send-keys` |
| wait | `wait output --match <sentinel>` (2h timeout) | script signals `wait-for -S <chan>`; Go blocks in `wait-for <chan>` |
| read | `pane read --source recent-unwrapped` | `capture-pane -p -J -S -1000` |
| dispose | `pane focus`/`tab focus`, then close | `select-window` + `select-pane`, then `kill-pane` |

Constraints, each learned the hard way:
- **The terminal must be opened empty, so the user's own shell starts in it**, and the script typed in afterwards. A pane created *with* a command runs no shell, so no startup file is sourced: `$EDITOR`, `$PATH`, `$SSH_AUTH_SOCK` and everything else the user configures never arrive. tmux originally passed the script as the pane's command, and `jj describe` fell over trying to run jj's built-in default editor (`nano`) because `$EDITOR` — set in `.zshrc` — wasn't there. Note `tmux show-environment -g` is what a new pane inherits: the tmux *server's* environment from whenever it started, not Jutsu's. Forwarding a hand-picked list of variables instead was rejected — it only ever encodes one machine's setup.
- **Never pipe or redirect the command's stdout** — it must own the pane's tty or full-screen editors refuse to draw (`Vim: Warning: Output is not to a terminal`). That's why output is scraped back afterwards instead of tee'd.
- **The command runs in a `( … )` subshell** (`muxScript()`). Without it, a command ending in `exit` takes the wrapper script down with it — no exit code written, no completion reported, and the wait blocks until its timeout.
- **Focus is handed back explicitly *before* disposing**, in both backends, rather than trusting where the multiplexer moves it after a close — for a closing tmux *window* that isn't reliably Jutsu. Note `herdr tab create` and `pane split` don't focus the new terminal unless passed `--focus`; tmux's `split-window`/`new-window` do unless passed `-d`.
- **A tmux pane dies the instant its command exits**, taking the transcript with it, so the script blocks on a second `wait-for` channel after signalling; `kill-pane` is what actually releases it.
- **`tmux wait-for` latches** — a signal sent with nobody waiting is remembered, so a fast command finishing before Go starts waiting is not a race (verified against 3.7b).
- **`capture-pane -J`** joins wrapped lines *and* preserves trailing spaces, with no flag for the former alone — hence `trimTrailingSpaces()`.
- **`send-keys` waits for the shell to draw its prompt first** (`waitForPrompt()`, ~3s cap). Keystrokes sent to a shell that is still sourcing its rc can be swallowed, and a swallowed keystroke is the worst failure this design has: the script never runs, nothing signals `wait-for`, and the handoff hangs until its 2h ceiling.

Scraping beats the pty tee here: a multiplexer's emulator keeps the alternate screen out of the scrollback buffer, so an editor's redraw simply isn't in the transcript — no alt-screen marker hunting needed. `trimPaneTranscript()` (in `mux_exec.go`, used by both) cuts the shell's echo of the run line off the front and the sentinel off the back. `live_mux_test.go` exercises the real cycle against whichever multiplexer is running (opt-in via `JUTSU_LIVE_MUX=1`) — re-run it from inside each after upgrading either.

**One accepted risk in the pty capture** (`pty_exec.go`): the alt-screen-exit marker is a heuristic — tools that don't use the alternate-screen convention (some merge tools, non-default `$EDITOR` configs) leave nothing to capture, and Jutsu falls back to the canned message rather than guess. (A second risk here used to be that the `stdin → pty` forwarding goroutine outlived `Run()` and could race Bubble Tea's restored input reader for the first post-handoff keystroke, dropping it — fixed by reading through `github.com/muesli/cancelreader` (the same mechanism Bubble Tea's own input loop uses, see `uv.NewCancelReader` in `charm.land/bubbletea/v2`'s `tty.go`) and calling `cr.Cancel()` to reliably interrupt that goroutine's blocked `Read` before joining it via `wg`, closing the race window rather than just narrowing it. An earlier attempt used `os.File.SetReadDeadline` instead, which doesn't reliably interrupt an in-flight blocking read on a tty — that made things worse, hanging the TUI resume until the next real keystroke, before the cancelreader-based fix replaced it.)
