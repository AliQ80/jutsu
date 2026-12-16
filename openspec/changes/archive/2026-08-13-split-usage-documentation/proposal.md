## Why

The published Usage Guide currently combines interface orientation, command selection, flags, inputs, global options, execution behavior, and output handling into one long page. Splitting these distinct concepts into focused pages will make the documentation easier to scan, link to, and use while preserving the existing `/usage/` entry point.

## What Changes

- Keep `/usage/` as a concise overview and navigation hub.
- Publish focused Usage pages for:
  - interface and panes
  - keyboard navigation
  - commands and subcommands
  - flags and flag states
  - inputs and validation
  - global options
  - command execution and terminal handoffs
  - output and documentation panes
- Update the documentation sidebar and in-page links to expose the new hierarchy.
- Keep Commands, Flags, Inputs, and Global Options as separate concepts because each answers a different user question.
- Reconcile the existing workflow/tutorial pages with the new canonical topic pages to avoid duplicated or contradictory guidance.
- Preserve the public `/usage/` URL and the existing documentation-site theme, base path, and deployment behavior.

## Capabilities

### New Capabilities

### Modified Capabilities

- `documentation-site`: The published documentation site's Usage content and navigation are reorganized into focused, interlinked pages without changing Jutsu behavior or the site's public entry point.

## Impact

- Affected content under `docs/src/content/docs/`, especially the current `usage.md` and workflow pages.
- Affected Starlight sidebar configuration in `docs/astro.config.mjs`.
- Internal documentation links and landing-page references may need to point to the new Usage pages.
- No Go code, command catalog, runtime behavior, dependencies, deployment workflow, or public `/usage/` URL changes are required.
