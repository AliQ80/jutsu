## Why

Jutsu's command catalog and supported-version indicator target jj 0.44.0, so they cannot accurately represent the installed and current jj 0.46.0 CLI. Updating the compatibility contract now makes newly available workflows discoverable while keeping command metadata and interactive behavior aligned with the supported release.

## What Changes

- Add jj 0.46.0's `converge`, `file edit`, `file delete`, `workspace remove`, and `util diff` composer workflows, including terminal handoff where required.
- Add the documented configuration, undo/redo, bisect, workspace, and run options introduced in the target CLI; describe relevant workspace behavior changes.
- Update the supported jj version indicator and compatibility documentation/tests to 0.46.0.
- Do not add repeatable `git push --remote` composition or expose converge's completion-only `-i` option.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `jj-vcs-compatibility`: Update the command-composer, behavior-description, and supported-version requirements from jj 0.44.0 to jj 0.46.0.

## Impact

The jj command catalog, interactive invocation routing, compatibility version metadata, generated command descriptions, and their tests are affected. No dependency or public API change is expected. `workspace remove` accepts a workspace name, removes the corresponding workspace, and deletes its directory; help must clearly communicate this destructive effect.
