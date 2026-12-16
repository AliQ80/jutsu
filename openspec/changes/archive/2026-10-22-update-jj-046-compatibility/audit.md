# Frozen jj 0.46.0 catalog audit

Durable baseline evidence for tasks 1.2/3.2. The audit used only the frozen snapshot in `/tmp/opencode/jj-audit-baseline-dAekSu/` (including `jj_commands.go`, `markdown-help.md`, `completion.bash`, `pre-generator.go`, and `version.txt`, which reports `jj 0.46.0`). The concurrently edited catalog was not used; catalog line numbers below refer to the frozen baseline, not the subsequently edited file. Counts below are the frozen Go-test results in `/tmp/opencode/audit0460/FINAL-REPORT.md`, not the superseded preliminary `compare.py` output.

| Audit area | Finding |
|---|---|
| Catalog/document structure | 159 static catalog paths vs 126 Markdown help section paths. The 38 catalog-only paths are `bench`, `debug`, and `help <keyword>` pseudo/internal groups, not ordinary missing commands. |
| Help-only paths | Seven total: root pseudo-node; `util backend` (parent pseudo-node) and `util diff`; `converge`; `file delete`; `file edit`; and `workspace remove`. The completion root list corroborates `converge` (`completion.bash:43–44,554`). The five ordinary command paths are help-only relative to catalog; the comparison cannot establish intent. `converge` was introduced in v0.45.0; the other four in v0.46.0. |
| Options and arguments | 509 static option spellings were compared for documented paths; 79 argument names matched docs sections, with no missing argument descriptions among those matches. These are scoped structural counts, not universal CLI-parity measures. |
| Description generation | 625 generator proposals; 0 differed from the post-generator frozen catalog, while 59 differed from `pre-generator.go`. This supports 59 prior description changes; literal comparison does not establish semantic equivalence. |
| Positional requiredness | Frozen Markdown help renders `operation integrate <OPERATION>` and `workspace rename <NEW_WORKSPACE_NAME>` as required, while catalog `Arg.Required` is false (`jj_commands.go:946,1540`). The audit treats these as probable requiredness drift; parent independently verified the CLI behavior. |

## Separately triaged findings (no changes made here)

- `jj restore -r` is already present in the UI but its catalog description says “Prints an error. DO NOT USE” (`jj_commands.go:323,333`): stale/invalid UI data, not a new 0.46 option.
- `jj bookmark move -f/-t` aliases are accepted but not surfaced; the catalog has `--from`/`--to` (`jj_commands.go:691–698`). `NAMES` is an alternation usage group, so the requiredness parser cannot map it reliably (frozen report `:23,35`).
- `jj op revert --what` is a help-only experimental option; catalog `op revert` has no flags (`jj_commands.go:931–936`; frozen report `:35`).
- The two required positional-argument mismatches above are also separate follow-ups. None of these items is changed by this audit note.

Other discrepancy classifications: static-only `--command` is deprecated; `new --edit` is a no-op paired with `--no-edit`; `run -x/--exec` is deprecated/legacy; and `-d` aliases for revision/destination options are accepted by help but absent from catalog `Alternates` (canonical options are already represented; see `jj_commands.go:391,412,430,473,507,1023`). These are not established as new v0.46 functionality. Global `--color` and other global flags were intentionally excluded from per-command comparison. Help pseudo/debug/bench nodes were not counted as normal missing UI commands. Completion-only `converge -i` and repeatable `git push --remote` UI behavior were outside parity claims; the snapshot has no converge catalog entry, while git-push has one `--remote` option and no positional args (`jj_commands.go:571,576`).

## Attribution and limits

Release references: [jj v0.45.0](https://github.com/jj-vcs/jj/releases/tag/v0.45.0) and [jj v0.46.0](https://github.com/jj-vcs/jj/releases/tag/v0.46.0). The audit distinguishes requested release additions from earlier/deprecated catalog drift, but does not attribute every discrepancy to a particular release. It is not exhaustive completion-branch parsing or semantic-equivalence review; do not claim universal CLI parity. Option comparison is spelling-based, and positional requiredness matching is heuristic.

Exact frozen reproduction command:

```sh
cd /tmp/opencode/audit0460
go test -v main.go audit_test.go -run '^Test(Audit|PreGeneratorProposals)$'
```

The test parses frozen inputs and calls `collectEdits`; it does not invoke `main()` or `WriteFile` (`FINAL-REPORT.md:5–14`). The preliminary `compare.py` results are superseded because its `re.findall()` capture group discarded `--long` matches.

## Post-update check

The same temporary AST extractor found 165 catalog records after implementation (159 before): five new command paths (`converge`, `file edit`, `file delete`, `util diff`, `workspace remove`) plus the intentional third `file` category entry under Rewrite, with no removed paths. It also confirmed the requested option spellings and positional input names in the final catalog. Focused tests check required values, argv, category placement, flag conflicts, and interactive routing. No repeatable git-push remote input or completion-only converge `-i` was added.

Automated Go tests, vet, and strict OpenSpec validation passed. Manual TUI/editor and multiplexer handoff checks were not run because this execution environment has no interactive terminal or active multiplexer; the interactive-routing tests do not establish end-to-end terminal behavior.
