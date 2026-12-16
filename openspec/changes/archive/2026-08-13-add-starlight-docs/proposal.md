## Why

Jutsu's current installation and usage documentation is useful but is served only as repository Markdown, which makes it harder to discover, navigate, and present with screenshots. A dedicated Starlight site will provide a polished, searchable home for Jutsu guidance while keeping the current documents available as migration references.

## What Changes

- Preserve the current `docs/` Markdown and image content under `legacy-docs/` as a temporary reference copy.
- Add a new Astro/Starlight documentation project in `docs/`.
- Publish the existing installation and usage guidance through the new site.
- Add screenshots, interface explanations, and selected Jutsu-focused tutorials/workflows.
- Use `starlight-theme-terminal` without changing its visual theme.
- Deploy the static site to GitHub Pages at `https://aliq80.github.io/jutsu/`.
- Keep the content focused on Jutsu rather than duplicating the comprehensive jj command reference.

## Capabilities

### New Capabilities

- `documentation-site`: A published, navigable Starlight documentation site for installing and using Jutsu, including screenshots and focused workflows.

### Modified Capabilities

- None.

## Impact

- Adds an Astro/Starlight project, Node dependencies, and a site build configuration under `docs/`.
- Adds GitHub Pages deployment automation alongside the existing Go CI and release workflows.
- Requires repository Pages configuration to use GitHub Actions as the deployment source.
- Requires updating repository-facing documentation and asset references after the legacy directory move.
- Does not change the Jutsu binary, Go APIs, command behavior, or jj command catalog.
