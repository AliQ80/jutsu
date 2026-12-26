# Tasks

## 1. Supported version

- [x] 1.1 Set the compatibility target in `main.go` to `0.47.1`. Update the version cases in `unit_catalog_v0440_test.go` and `unit_aboutmodal_test.go`: 0.47.0 and 0.47.1 work, with and without a build code; 0.46.0 is older; 0.48.0 is newer. Verify with `go test ./...`.
- [x] 1.2 Update the jj version in `AGENTS.md`, and state there that help text always comes from jj, with no edits of our own (design decision 2). Verify that a search for `0.46` outside `openspec/changes/archive` finds only text that is meant to be about 0.46.

## 2. Command catalog

- [x] 2.1 Add `--skip-binary` and `--binary-as-text` to `file search` in `jj_commands.go`, each listing the other as a conflict. Test the built arguments, that choosing one clears the other, and that both still combine with `--name-only` and `-n`.
- [x] 2.2 After the catalog edits in 2.1 and 3.1, run the description generator with jj 0.47.1 and keep its output as it is (design decision 2). Verify that a second run changes nothing, that the text changes are only the five from 0.47 and the six listed in design decision 2, apart from the edits of 2.1 and 3.1, and that tests cover the `:editor` and workspace-config wording. Update tests that expect the old project wording.

## 3. Older catalog fixes

- [x] 3.1 In `jj_commands.go`: remove `restore -r`; mark `OPERATION` of `operation integrate` and `NEW_WORKSPACE_NAME` of `workspace rename` as required; add `operation revert --what`; add `-s`/`--summary`, `--stat`, `--types` and `--name-only` to `util diff` as mutually exclusive options (design decision 7); use `-f` and `-t` as the values for `bookmark move` `from` and `to` (design decision 5). Test each one: the option is gone, an empty required field blocks execution, and the built arguments and docs labels are right.
- [x] 3.2 Replace `jj-zsh.sh` with the output of `jj util completion zsh` from the installed jj 0.47.1 (design decision 6). Verify that it is identical to that output, contains `converge`, `bench` and `--skip-binary`, and that every command and option in it is in the catalog or is one of the exceptions in design decision 6. Do this check after 3.3.
- [x] 3.3 Name the `converge` option `revision`, so its label is `-r, --revision` (the built command keeps `-r`), and add the alias `d` to `bookmark delete`. Test both labels.

## 4. `next` and `prev` questions

- [x] 4.1 Hand `next` and `prev` to a real terminal after jj's "Cannot prompt for input" failure (design decisions 3 and 4). Test: both commands retry, also with a global option set; success, another failure, and another command with the same message do not retry; a failed handoff does not start a second one.
- [x] 4.2 Update the interactive section of `AGENTS.md` for this retry. Verify that it matches the code.

## 5. Docs

- [x] 5.1 Add a short note to the prerequisites in `docs/src/content/docs/installation.md`: Jutsu supports jj 0.47, and Linux users should choose 0.47.1 because the official 0.47.0 Linux download crashes. Verify that the docs build passes.

## 6. Whole change

- [x] 6.1 Run `go fmt ./...`, `go vet ./...`, `go test ./...` and `openspec validate support-jj-047`; all pass (its two "very long" warnings come from the existing spec).
- [x] 6.2 In a throwaway repo with jj 0.47.1, run Jutsu and check: the green mark and About text; `file search` with each new option on a binary file; `bookmark move`, `workspace rename`, `operation revert --what repo`, and `util diff` with each of the four options (it runs without an error; empty output is expected); `next` and `prev` with one candidate (stays in Jutsu) and with two (terminal opens; answer by number, by change ID prefix, and cancel with Ctrl+D). Do the two-candidate case once outside a multiplexer and once in tmux or herdr. Record the results.

## Workflow follow-up

- When the specs are synced, also change "jj 0.46.0 CLI" to "supported jj CLI" in the Purpose of `openspec/specs/jj-vcs-compatibility/spec.md`; a spec delta cannot change a Purpose.
