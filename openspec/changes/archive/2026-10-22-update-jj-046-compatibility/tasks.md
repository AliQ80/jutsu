## 1. Verify jj 0.46.0 metadata

- [x] 1.1 Check `jj --help`, relevant `jj util markdown-help` output, and the saved Bash completion for each requested command, flag, choice group, and positional argument; verify from CLI help that config `--file <PATH>` is a required mutually exclusive target choice for `edit`, `set`, and `unset`, and record only supported 0.46.0 behavior.
- [x] 1.2 Audit the full existing command catalog against the installed jj 0.46.0 CLI, including command paths, aliases, options, required inputs, positional arguments, and descriptions; record both requested changes and unrelated pre-existing drift without expanding this change's implementation scope.

## 2. Update the command catalog

- [x] 2.1 Add `converge`, `file edit`, `file delete`, `workspace remove`, and `util diff` using existing command-path and positional-argument conventions.
- [x] 2.2 Add the documented config `--file` choice group, undo/redo `--allow-cross-workspace`, `bisect run --trust-endpoints`, workspace-add colocation choice group, and `run --sparse-patterns`.
- [x] 2.3 Configure converge's default terminal handoff and `--no-interactive` exception, and route `file edit` through the existing interactive handoff.
- [x] 2.4 Refresh generated descriptions for existing entries, including workspace lifecycle behavior and git-push remote pattern/multiple-remote semantics, without adding repeatable `--remote` composition.
- [x] 2.5 Set the compatibility target to jj 0.46.0 and replace the version-specific 0.44.0 unit test with 0.46.0 assertions.

## 3. Verify behavior and compatibility

- [x] 3.1 Add or update focused tests for command construction and argument ordering, required inputs and mutually exclusive flags, interactive routing, and version-indicator behavior; retain relevant coverage for unchanged commands.
- [x] 3.2 Complete and document the full catalog-versus-installed-jj-0.46.0 audit; triage unrelated pre-existing drift separately for follow-up rather than silently expanding this change, and confirm converge's completion-only `-i` and repeatable `git push --remote` remain unsupported in composition.
- [x] 3.3 Run `openspec validate update-jj-046-compatibility --type change`, `go test ./...`, and `go vet ./...`; manually exercise converge prompt/non-interactive paths and file-edit handoff in the TUI when feasible.
