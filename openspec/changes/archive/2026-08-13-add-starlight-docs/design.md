## Context

The repository is currently a Go application with Markdown documentation in `docs/`, a README that links to those files and displays `docs/images/hero.png`, and separate GitHub Actions workflows for Go validation and releases. There is no existing Node project. The documentation site must use the GitHub Pages project-site URL for `AliQ80/jutsu`, and the selected `starlight-theme-terminal` plugin is designed for current Astro/Starlight releases and already handles the project base path in its header.

## Goals / Non-Goals

**Goals:**

- Make `docs/` the self-contained Astro/Starlight site directory.
- Preserve the current documents under `legacy-docs/` during migration.
- Migrate installation and usage content into a navigable site and expand it with screenshots and Jutsu-focused workflows.
- Deploy static output to `https://aliq80.github.io/jutsu/` through GitHub Actions.
- Use `starlight-theme-terminal` as provided, with no replacement theme or custom visual layer.
- Keep the Go build, test, vet, and release workflows independent from the documentation build.

**Non-Goals:**

- Building a complete jj command reference.
- Changing Jutsu runtime behavior, Go APIs, or the command catalog.
- Introducing a custom domain, server-side rendering, dynamic site features, or a documentation versioning system.
- Reworking the terminal theme's palette, typography, component overrides, or interaction design.

## Decisions

### Keep the new site in `docs/` and move the current source to `legacy-docs/`

The existing `docs/` directory is the natural public documentation location, but it cannot simultaneously be the Astro project root and retain its current flat Markdown layout. The migration will therefore move the current Markdown and image tree to `legacy-docs/`, then create the Starlight project in `docs/`. This keeps the legacy source available for comparison and gives the new site a conventional isolated content tree.

An alternative would be to put the Astro project in `docs-site/`, but that would preserve two similarly named documentation roots and conflict with the requested final layout.

### Use a standalone npm project rather than a repository-wide workspace

The repository has no existing JavaScript tooling. The new `docs/` project will own its package manifest and lockfile and will install Astro, Starlight, and the terminal theme locally. This avoids adding a workspace layer to the Go project and lets documentation dependencies evolve independently.

The theme's own repository uses pnpm, but the project does not need to adopt that workspace arrangement; a standard npm project is sufficient for the published site.

### Configure the site as a GitHub Pages project site

The Astro configuration will use the repository's Pages origin as `site` and `/jutsu` as `base`. The site will remain static so GitHub Pages can serve the generated output directly. Astro's default output directory will be retained: a production build from the `docs/` project writes the deployable website to `docs/dist/`. Content links and asset references must be written in a base-aware manner rather than assuming the site is hosted at `/`.

### Register `starlight-theme-terminal` without overriding it

The theme will be installed as a Starlight plugin and registered without custom header, theme-selector, CSS, or palette overrides. This preserves the selected visual design and avoids conflicts with the plugin's component replacements and Expressive Code configuration.

### Treat content migration as editorial work, not command-catalog generation

The existing installation and usage pages will be adapted into Starlight content, then supplemented with screenshots, interface tours, and workflows such as composing commands, handling inputs, using global options, and executing interactive or remote operations. The `jj_commands.go` catalog will not become a generated documentation source; comprehensive jj reference material remains out of scope.

### Deploy through a dedicated Pages workflow

The repository will receive a documentation deployment workflow separate from the Go CI and release workflows. It will build the `docs/` project on pushes to `main` and on manual dispatch, upload `docs/dist/`, and deploy it with GitHub Pages permissions. Repository Pages settings will be configured once to use GitHub Actions as the source.

## Risks / Trade-offs

- **[Project-site paths can break assets or links]** → Configure and test the `/jutsu` base path locally and in the deployed preview; avoid root-relative links that omit the base.
- **[Moving `docs/` can leave stale README or repository links]** → Search for references to `docs/` and update repository-facing links and image references as part of migration.
- **[The terminal theme is a relatively young external dependency]** → Pin resolved dependency versions in the lockfile and require a successful site build before deployment.
- **[Screenshots can make the site unnecessarily heavy]** → Resize and optimize images before adding them, and keep screenshots focused on explaining workflows.
- **[Legacy and migrated content can diverge]** → Treat `docs/` as the future published source and keep `legacy-docs/` explicitly temporary for reference only.
- **[A Pages deployment can be green while repository settings are wrong]** → Configure the Pages source as GitHub Actions and verify the first published URL after the workflow succeeds.

## Migration Plan

1. Move the current documentation files and image assets to `legacy-docs/` without deleting the reference copy.
2. Scaffold the Astro/Starlight project in `docs/`, install the selected theme, and configure the GitHub Pages site/base values.
3. Migrate and polish the installation and usage content, then add screenshots and focused workflow/tutorial pages.
4. Update README and repository links to distinguish the hosted documentation from the legacy source.
5. Add and locally validate the Pages workflow.
6. Set the repository Pages source to GitHub Actions and run the first deployment from `main`.
7. If deployment must be rolled back, disable or revert the documentation workflow and restore the previous repository links; the `legacy-docs/` copy remains available throughout the transition.
