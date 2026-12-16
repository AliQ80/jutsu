## 1. Reconcile catalog metadata

- [x] 1.1 Extend flag metadata and rendering to retain multiple equivalent spellings, with one deterministic primary spelling used for execution and all remaining spellings shown as accepted aliases.
- [x] 1.2 Review every missing command, subcommand, flag, and alias identified from `jj-zsh.sh`, and map its arguments, input requirements, conflicts, interactive behavior, primary execution spelling, and alternate aliases to catalog conventions.
- [x] 1.3 Add the missing `bench`, `debug`, Git colocation, `git remote set-url`, `git root`, and `version` command paths to `jj_commands.go`.
- [x] 1.4 Add missing options, short aliases, and corrected option spellings to existing command catalog entries without reintroducing removed options.

## 2. Validate composer behavior

- [x] 2.1 Add or update focused catalog tests covering new command paths, representative input-taking flags, deterministic primary execution spellings, displayed alternate aliases, and `log --revision` command construction.
- [x] 2.2 Verify new interactive editor, tool, and picker options use the existing terminal-handoff behavior where required.
- [x] 2.3 Run `go run tools/gen-descriptions/main.go` to refresh generated command descriptions and argument metadata, then review its `jj_commands.go` changes.
- [x] 2.4 Run `go fmt ./...` and `go test ./...`.
- [x] 2.5 Compare the completed catalog against `jj-zsh.sh` to confirm no identified commands, subcommands, or flags remain missing.

## 3. Correct command placement

- [x] 3.1 Move `version` into Tools immediately before `help`, and move `git root` immediately after `git init`; update placement tests and run `go test ./...`.
