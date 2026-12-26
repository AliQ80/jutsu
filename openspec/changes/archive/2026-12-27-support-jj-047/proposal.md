# Proposal

## Why

Jutsu targets jj 0.46.0, so with jj 0.47.1 installed it shows a red "newer than the supported" mark and does not offer the options that 0.47 added. Separately, `jj next` and `jj prev` fail in Jutsu when several commits are possible, because jj asks a question that the user has no way to answer. jj 0.47 changed that same prompt, so both are handled together.

## What Changes

- Support jj 0.47.0 and 0.47.1. jj 0.46 and older now show as older than supported; 0.48 and later show as newer.
- Offer `--skip-binary` and `--binary-as-text` for `file search`, as mutually exclusive options.
- Refresh the help that changed in 0.47: `resolve`, `resolve --tool`, `config gc`, `file search` and `git init --git-repo`.
- Use jj's own help text everywhere. Six texts that this project had rewritten go back to jj's wording, and `AGENTS.md` states the rule.
- Offer `-s`/`--summary`, `--stat`, `--types` and `--name-only` for `util diff`, which jj accepts but leaves out of its help.
- When `next` or `prev` has to ask which commit to target, open a real terminal so the user can answer. When there is nothing to ask, they still run directly in Jutsu.
- Fix seven older places where the catalog does not match jj: name the `converge` option `--revision`; show the short name `d` of `bookmark delete`; remove `restore -r`, which jj always rejects; require the operation for `operation integrate` and the new name for `workspace rename`; offer `operation revert --what`; show `-f` and `-t` for `bookmark move`.
- Refresh `jj-zsh.sh`, the zsh completion file that the spec uses as a reference, from jj 0.47.1.
- Say in the installation docs that Linux users should choose jj 0.47.1, because the official 0.47.0 Linux download is broken.
- Remove this repo's own copies of the OpenSpec skills under `.agents/skills/openspec-*`; the global ones replace them.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `jj-vcs-compatibility`: supported version, `file search` options, help text that always follows jj, the `util diff` options, the seven older catalog fixes, and the terminal for `next`/`prev` questions.
- `about-modal`: version examples for the jj status.

## Impact

`main.go`, `jj_commands.go`, `jj-zsh.sh`, `model.go`, `commands_exec.go`, their tests, `AGENTS.md` and `docs/src/content/docs/installation.md`. No new dependency. Users on jj 0.46 see the red mark, and the two new `file search` options fail there.
