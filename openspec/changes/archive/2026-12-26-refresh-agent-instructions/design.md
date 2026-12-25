## Context

`AGENTS.md` is the one instruction file for every coding agent; `CLAUDE.md` only includes it. This change sits on top of the user's change that starts tracking both files.

## Goals / Non-Goals

**Goals:** every statement is true for the current code, the missing rules are there, and the file is shorter than its present 122 lines.

**Non-Goals:** a rewrite from scratch, a full feature manual (the README, docs site and `openspec/specs/` do that), or any change to app code.

## Decisions

1. **Correct and trim, not rewrite.** The structure and most rules are still good. A rewrite risks losing constraints that were learned from real failures.
2. **Name functions and files, not line numbers.** Line numbers go stale first. This includes the lipgloss and bubbles references.
3. **Keep a rule, drop its history.** Keep what an agent must do or avoid, with a reason of a few words. Remove how the bug was found and which earlier fixes failed.
4. **Every handoff constraint survives as one line.** Some of them may be explained nowhere else. Before cutting a reason, check that a code comment holds it; if none does, keep the reason in `AGENTS.md`.

### Outline

1. Title and one-line purpose
2. Agent workflow rules
3. Commands and checks
4. Project workflow (OpenSpec, change folders, docs site, releases)
5. Architecture (data flow, focus areas and keys, building a command, layout, flags, pop-ups)
6. Known fragile points
7. Interactive commands and multiplexer handoff

### Corrections

| Now in AGENTS.md | Correct |
|---|---|
| Title `# CLAUDE.md`, "guidance to Claude Code" | `# AGENTS.md`, guidance to coding agents |
| `gh_grep` as a given | Optional: use it if it is available |
| 6 panes, command bar is pane 5 | 8 focus areas: 0-3 composer, 4 output, 5 inputs, 6 command bar, 7 docs |
| `buildCommandString()` | `buildInvocation()`, which keeps the literal `argv` apart from the short and long display text |
| Flags are always appended at the end | Global flags right after `jj`; then args, then flags; `FlagsBeforeArgs` reverses the last two (`config set`) |
| Layout has 4 cases and panes disappear | The four composer panes always show at fixed widths; row heights come from `paneRows()`, shared by drawing, sizing and mouse clicks |
| Output scroll is not clamped | Remove: fixed |
| Help bar black strip | Remove: obsolete |
| `--range` is the only mandatory flag | `bisect run --range`, `interdiff --from/--to`, `file search --pattern`, `revert --revision` |
| `flagSelectedStyle` (peach) | `activeSelectionStyle` (sapphire) |
| gen-descriptions parses `jj --help`, only descriptions | Reads `jj util markdown-help`; rewrites descriptions and can update existing aliases |
| herdr `wait output` | herdr `pane wait-output` |
| `wordwrap_test.go`, `model_interactive_test.go`, `live_mux_test.go` | `unit_wordwrap_test.go`, `unit_model_interactive_test.go`, `unit_z_mux_integration_test.go` |
| `test-jj` section | Remove; add a short automated-test note, including `JUTSU_LIVE_MUX=1` for the live test |
| `ROADMAP.md`, `--tool` postponed | Remove both: the file does not exist and `--tool` shipped |

### Additions

- **Literal arguments:** what the user types reaches jj as typed, never through a shell. Variadic positional fields are split on spaces. The multiplexer script is the one shell boundary, and `shellQuoteArgs()` protects it.
- **Pop-ups:** call `freezeBackdrop()` before setting the flag that opens the pop-up.
- **Features and where they live:** updater (`updater*.go`), global options, sort picker, command recall, About, host-key and sign-in prompts.
- **Keys:** `o/O`, `d/D`, `i`, `g`, `r`, `?`, `c`, `;`, `Tab`, `Esc`, `q`, each with where it applies. Confirm each against the key handlers.
- **Workflow:** plans in `openspec/changes/<name>/`, one change folder beside the repo per change, no commit or push without the user's yes. `docs/` has its own `AGENTS.md`. A `v*` tag starts the release workflow; a push to `main` publishes the docs site.
- **CI:** vet, tests, and builds for Linux, macOS and Windows on amd64 and arm64, plus the Windows installer tests.
- **jj version:** the catalog targets jj 0.46.0. Check `jj --version` before running gen-descriptions, because a newer jj brings in newer text.

## Risks / Trade-offs

- [A trimmed line held the only copy of a reason] → decision 4, and Reviewer compares the old and new handoff parts rule by rule.
- [The table above has a mistake] → the code wins. Builder checks each row while writing and reports any difference.
- [The file goes stale again] → no line numbers, and a rule in the file: a change that makes a statement here untrue updates it in the same change.
