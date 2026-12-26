# AGENTS.md

Guidance for coding agents working on Jutsu.

## Agent Workflow Rules

- This is a Jujutsu-managed repository. Use `jj` and the `jj` skill for repository state and history operations whenever possible. Do not use Git to mutate repository state or history; read-only Git inspection is permitted when needed for interoperability or diagnostics.
- Never commit or push changes, using either `jj` or Git, without explicit approval in the current user request. A request to edit or implement code does not imply approval to commit or publish it.
- Prefer `codegraph` for code discovery and structural searches whenever applicable. Use direct file reads/searches for exact known files, literals, configuration, non-code documents, or when the MCP results are insufficient.
- When available, use `gh_grep` to look up code examples on GitHub.
- Update any statement in this file that your change makes untrue as part of that same change.

## Commands

```bash
go run .              # Run in development
go build -o jutsu .  # Build binary
go fmt ./...          # Format code
go vet ./...          # Lint
go test ./...          # Run automated tests
```

## Tools

```bash
go run tools/gen-descriptions/main.go  # Use `jj util markdown-help` to refresh catalog text in jj_commands.go
```

The catalog targets jj 0.47.1. Help text always comes from jj, without edits or additions by Jutsu. Check `jj --version` before regenerating because a newer CLI can import newer text. The generator refreshes descriptions, summaries, required usage and existing flag aliases.

Re-run it after adding commands to `jj_commands.go`, or when moving the catalog to a newer jj.

## Testing

Automated tests include `unit_wordwrap_test.go` for wrapping and `unit_model_interactive_test.go` for handoff routing.

## Project workflow

- Keep OpenSpec plans under `openspec/changes/<name>/` and work in one jj workspace folder beside the repo per change.
- The docs site has its own instructions in `docs/AGENTS.md`. Pushing to `main` runs the docs publish workflow. Pushing a `v*` tag runs the release workflow.
- CI runs vet, tests, cross-builds for Linux, macOS and Windows on amd64 and arm64, and Windows installer checks.

## Architecture

Jutsu is a Bubble Tea v2 terminal interface for composing and running `jj` commands.

Use `charm.land/*` imports for Bubble Tea v2 and its companion libraries.

### Data flow

```
jj_commands.go  →  model.go (state)  →  view.go (render)
                       ↑  ↓
                 commands_exec.go (async exec via tea.Cmd)
```

- `jj_commands.go` — static command database (categories → commands → subcommands → flags). **Add new jj commands here.**
- `model.go` — `mainModel` struct + `Init()` / `Update()`. `buildInvocation()` keeps the literal argument list (`argv`) separate from the short and long display strings.
- Edit rendering and layout in `view.go` and keep the shared geometry in sync with the model.
- Define Lip Gloss styles in `styles.go`, which holds the Catppuccin Mocha palette. Do not add inline styles elsewhere (the focused scrollbar thumb in `view.go` is the one existing exception).
- `commands_exec.go` runs commands asynchronously via `tea.Cmd`. `Update()` uses `execResultMsg` to populate the output.

### Focus / pane system

Focus areas 0–3 are Categories, Commands, Subcommands and Flags. Output is 4, inputs 5, command bar 6 and docs 7. Within the composer, `h`/`l` move between panes.

- `o` / `d` focus output / docs, restore their normal size while enlarged, or return to the last composer pane from normal size. `O` / `D` enlarge the corresponding view or exit it to the composer. These keys are inactive in inputs or while the other view is enlarged.
- `i` focuses the first available input from a normal navigation pane. `;` opens the picker from a focused sort-key input.
- `g` opens global options, `r` recalls the last executed command if one exists, `?` opens About and `q` quits from navigation panes, including enlarged output or docs.
- `c` copies from output, docs or the command bar. `Tab` focuses the command bar from composer, inputs, output or docs, with validation in composer and inputs. `Esc` returns to the last composer pane from inputs, output, docs or the command bar. Open pop-ups handle their own keys first.

### Invocation and pop-ups

- In the composed argument list, global options follow `jj` immediately. Positional arguments normally precede command flags. `FlagsBeforeArgs` puts flags first for `config set`. Captured-output execution inserts `--color=always` immediately after `jj`.
- Keep user field values literal. Split variadic positional fields on whitespace. Pass arguments directly to jj for ordinary execution and quote each one with `shellQuoteArgs()` at the multiplexer script boundary.
- Call `freezeBackdrop()` before setting the flag that opens a pop-up.
- Global options, command recall, About, the sort picker, and SSH host-key and sign-in prompts are wired through `model.go`. Sort choices live in `choice_provider.go`. The in-app updater lives in `updater*.go`, with UI handling in `updater_model.go`.

### Known fragile points

- Keep docs drawing and viewport sizing in sync through `docsContentDims()`. When focus and width change together, capture the original docs before changing focus, call `layoutViewports()`, then re-wrap the captured text with `setDocsContent()`. Use `refreshDocs()` when the content should be fetched again.
- Lip Gloss width wraps and height does not clip. Fit or pre-measure contents before rendering fixed-size boxes so extra rows do not push the help bar off-screen.
- Keep the extra input column reserved in `layoutViewports()` while Bubbles textinput can show one extra column when scrolling left. That overflow can wrap and grow the input box.

### Mandatory flags

`Flag.Mandatory` keeps a flag selected and prevents toggling it off. This applies to `bisect run --range`, `interdiff --from/--to`, `file search --pattern` and `revert --revision`. These use `flagMandatoryStyle` (sapphire background). Unfocused toggleable selections use `activeSelectionStyle` (sapphire text).

### Conflicting flags

`Flag.ConflictingFlags` lists conflicting flag values. Declare conflicts on both flags by convention. `flagsConflict()` checks either direction. Selecting a conflict clears the previous selection and its input. The view uses `isConflicted()` to show the blocked flag's `[-]` marker.

Incomplete required inputs trigger a 400 ms validation flash on guarded navigation or execution. Use `hasIncompleteInputs()` for these checks.

### Dynamic layout

The normal layout always draws all four composer panes at fixed widths. `paneRows()` supplies row boundaries for rendering, viewport sizing and mouse hit-testing.

### Interactive commands and terminal handoff

- Mark statically interactive commands, subcommands or flags with `Interactive` in `jj_commands.go`. Use `isInteractiveInvocation()` for interactivity that depends on the current inputs or selection.
- Route through `executeHandoff()`. Prefer a sibling terminal in a multiplexer so Jutsu keeps rendering. Use a split below Jutsu for credential prompts and a full tab/window for full-screen tools. tmux takes precedence when nested inside herdr because it owns Jutsu's terminal.
- Run `next` and `prev` with captured output first. If jj cannot prompt for a target, retry the same arguments using a plain terminal handoff. Other failures appear in the output pane.
- Outside a usable multiplexer, `pty_exec.go` suspends Jutsu with `tea.Exec` and uses a real pseudoterminal with bounded output capture. Use the tail after the last alternate-screen exit for full-screen tools and fall back to the status line when the tail is missing. Plain prompts can use the full capture. Cancel and join the input forwarder before Bubble Tea resumes reading. Windows uses `tea.ExecProcess` in `pty_exec_windows.go`. Keep automatic color flags out of interactive arguments.

### Multiplexer constraints

The shared sequence in `mux_exec.go` opens the terminal, runs the script, waits, reads the transcript, restores focus and disposes of the terminal. Backend details live in `herdr_exec.go` and `tmux_exec.go`.

- Open the terminal empty so the user's shell loads its startup files. Start the script afterward. Tmux panes inherit the server environment. Do not depend on forwarding a hand-picked set of variables from Jutsu.
- Never pipe or redirect the command's stdout. It must stay on the pane's terminal, or full-screen editors refuse to draw. Scrape scrollback afterward, where the multiplexer leaves out alternate-screen redraws.
- Run the command in the `muxScript()` subshell so an explicit exit still lets the wrapper report completion.
- Focus the new terminal on open (herdr needs `--focus`, tmux focuses by default). Restore focus to Jutsu explicitly before closing it.
- herdr waits on the sentinel with `pane wait-output` and reads `recent-unwrapped` scrollback.
- tmux waits for the prompt with `waitForPrompt()` before sending keys. Shell startup can swallow early input and leave the handoff waiting until timeout.
- tmux completion signals latch even if the waiter starts late. Block on a second `wait-for` channel until the transcript has been read and the pane is killed.
- tmux `capture-pane -J` joins wrapped lines and preserves trailing padding. Keep `trimTrailingSpaces()` after capture.
- Keep `trimPaneTranscript()` for both backends to remove the echoed script line and completion sentinel.

Run the opt-in test in `unit_z_mux_integration_test.go` with `JUTSU_LIVE_MUX=1 go test ./...` from each multiplexer after upgrading it.
