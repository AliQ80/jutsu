## 1. Establish the jj 0.44.0 source of truth

- [x] 1.1 Use a jj 0.44.0 environment to inspect `jj util markdown-help` for `git clone`, `git fetch`, `git push`, `file search`, `run`, `absorb`, and `tag`, recording the exact option names, aliases, value requirements, and summaries needed by the catalog.
- [x] 1.2 Confirm the release-specific behavior text for file-search output, tag fetching/pushing, and revision-run ordering before editing the catalog.

## 2. Update compatibility and command catalog

- [x] 2.1 Change the compatibility target in `main.go` from jj 0.43.0 to jj 0.44.0 without altering the existing version parsing or badge rendering behavior.
- [x] 2.2 Add the new jj 0.44.0 structural entries to `jj_commands.go`: `git clone --tag`, `git push --allow-conflicts`, `file search --name-only` and `-n`/`--line-number`, `run --passthrough`/`--ignore-changes`/`--ignore-errors`, `absorb -i`/`--interactive` and `--tool`, and `tag track`/`tag untrack`.
- [x] 2.3 Preserve the catalog's input types, aliases, required-value behavior, and Jutsu-specific metadata; mark both interactive absorb modes for TTY handoff and ensure the removed `git clone --fetch-tags` option is not present.

## 3. Refresh and reconcile jj help metadata

- [x] 3.1 Run `go run tools/gen-descriptions/main.go` with jj 0.44.0 installed to regenerate command, subcommand, argument, and option descriptions.
- [x] 3.2 Review the generated diff in `jj_commands.go`, correcting stale hand-written tag comments and confirming the descriptions accurately cover file-search output, `--name-only`, tag inclusion in `git push --all`, oldest-to-newest `run`, and the new run controls.

## 4. Add behavioral coverage

- [x] 4.1 Extend `unit_model_interactive_test.go` to verify ordinary `absorb` remains direct while `-i`/`--interactive` and `--tool` invoke the interactive path.
- [x] 4.2 Add or extend focused catalog assertions so the new flags/subcommands, aliases, input requirements, compatibility target, and absence of `--fetch-tags` are checked without depending on manual UI inspection.

## 5. Verify the release update

- [x] 5.1 Run `go fmt ./...` and inspect the resulting diff for unintended catalog or generated-description changes.
- [x] 5.2 Run `go vet ./...`, `go test ./...`, and `go build -o jutsu .` with the jj 0.44.0-compatible source tree.
- [x] 5.3 Exercise the affected composer flows and run the manual `../test-jj/` suite with jj 0.44.0, including file search output controls, tag operations, new run controls, and interactive absorb handoff.
