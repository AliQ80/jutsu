# Design

## Context

See `proposal.md` for the motivation. Facts checked against the real binaries:

- `jj util markdown-help` is identical in 0.47.0 and 0.47.1. Compared with 0.46.0 it adds two `file search` options and changes five help texts. No command or option was removed.
- jj rejects `--skip-binary` together with `--binary-as-text`. Each works with `--name-only` and `-n` as far as jj's argument check is concerned.
- The official 0.47.0 Linux (musl) build prints "stack limit reached" and crashes on `jj log`. 0.47.1 fixes it.
- A fresh `jj util completion zsh` from 0.47.1 lists no command that the catalog lacks. Besides the two `file search` options and the drift fixed here, it lists `-s`/`--summary`, `--stat`, `--types` and `--name-only` for `util diff`. jj leaves these out of its help. It accepts each one, but each printed nothing for two differing files, and `-s` with `--stat` is rejected as a conflict.
- `restore -r` always fails and points to `--from` and `--changes-in`. `operation integrate` and `workspace rename` fail without their argument.
- With no terminal, an ambiguous `next` or `prev` lists the candidates, exits with 1 and says `Cannot prompt for input since the output is not connected to a terminal`. The operation log does not change, apart from the usual snapshot of edited files. 0.46.0 gives the same message for `next`.

`classifyJJVersion()` compares only major and minor. `executeCommand()` runs jj detached from the terminal, and `execResultMsg` already classifies failures of remote Git commands that needed a prompt.

## Goals / Non-Goals

**Goals:** match the 0.47 command surface; let the user answer the `next`/`prev` question without slowing down the common case.

**Non-Goals:**

- Anything from jj 0.48, including the deprecation of `--allow-backwards`.
- Showing 0.46 as supported.
- A commit picker drawn by Jutsu.
- Terminal retry for commands other than `next` and `prev`.
- Changing how the description generator works.
- Correcting or adding to jj's help text.

## Decisions

1. **Target `0.47.1`.** It is the installed and working release, and the About text then names the version to get. The existing major/minor comparison makes 0.47.0 green too, so `classifyJJVersion()` stays as it is.
2. **Take the generator's output as it is.** The user wants the app true to jj, so help text always comes from jj, with no edits of our own. Besides the five texts that 0.47 changed, this replaces six texts written by this project: the Rewrite `file` group, `git push`, `run --sparse-patterns`, `workspace list`, `workspace root` and `workspace forget`. Accepted by the user: jj's text is wrong or incomplete for `git push` (several remotes do work), `run --sparse-patterns` (names a `--sparse-args` that does not exist) and `workspace forget` (the Git worktree link is removed), and Jutsu repeats that until jj fixes it.
3. **Run `next`/`prev` directly first, then hand off on the prompt failure.** In the `execResultMsg` handler, when the command is `next` or `prev`, it failed, and the output has jj's "Cannot prompt for input" message, run the same invocation again through `executeHandoff(inv, true)`. `plain` is right because this is a short line-based question: a small split in a multiplexer, else the current terminal. The retry is safe because the failed run did not move anything.
   - Alternative: mark both commands `Interactive`. Rejected: every `next` and `prev` would open another terminal, though most have one candidate.
   - Alternative: ask first with a pop-up, as for credentials. Rejected: one more key press with nothing to decide.
4. **Recognize the command from the literal arguments, not the display text,** as `isRemoteGitCommand()` does, so a value that contains the word does not count. Global options come before the command name and must not hide it. A handoff result arrives as its own message, so it cannot start another retry; keep it that way.

5. **Fix the older drift in its own task group,** so the 0.47 part can be checked alone. `bookmark move` follows the catalog's usual form: the short spelling is the `Value`, and the docs label adds the long one. The built command then uses `-f` and `-t`, as `restore` does. `operation revert --what` copies the existing `operation restore --what` entry, including the EXPERIMENTAL note.
6. **Refresh `jj-zsh.sh` as plain generator output, with no hand edits.** These entries stay in that file but not in the catalog: `restore -r`/`--revision`; the no-op `converge -i`/`--interactive`; and undescribed option spellings of a positional input that Jutsu already offers (`-r` for `abandon`, `arrange`, `describe`, `duplicate`, `edit`, `metaedit`, `parallelize` and `show`; `-o` for `new`). `help -k`/`--keyword` is offered as the help topics. Compared with jj's visible help, the only other differences are the two labels fixed in task 3.3. The file comes from the installed Arch build, which has `bench`; the official 0.47.1 build does not, so generating from that one would drop a command the spec requires.
7. **Offer the four hidden `util diff` options with jj's wording and no note.** jj has no help for them there, so copy the descriptions of the same options from `jj diff` in the catalog. They exclude each other, as in `jj diff`. The generator finds no match for them and leaves them alone. The user knows that jj 0.47.1 prints nothing for them.

## Risks / Trade-offs

- [jj rewords the message] → The user gets today's plain error, nothing worse. A test pins the text, and it is checked again at each version update.
- [The repo changes between the two runs] → jj asks again from the current state, as it would in a shell.
- [`resetCurrentFlags()` and the running state are skipped or done twice] → Follow what the normal handoff does when it finishes, and cover it with a test.
- [0.47.0 on Linux gets a green mark although its official build is broken] → The docs name 0.47.1. Builds from other sources can work, so Jutsu does not block it.
