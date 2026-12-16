## 1. Preserve the Existing Documentation

- [x] 1.1 Move the current `docs/` Markdown files and image assets into `legacy-docs/` without changing their content.
- [x] 1.2 Verify that `legacy-docs/installation.md`, `legacy-docs/usage.md`, and the existing hero image are present for migration reference.

## 2. Scaffold and Configure the Documentation Site

- [x] 2.1 Create the standalone npm-based Astro/Starlight project in `docs/` with its own package manifest and lockfile.
- [x] 2.2 Install and register `starlight-theme-terminal` without custom theme, palette, header, or theme-selector overrides.
- [x] 2.3 Configure static output for the GitHub Pages project site with `site` set to the AliQ80 Pages origin and `base` set to `/jutsu`.
- [x] 2.4 Establish the site navigation, home page structure, and base-aware asset/link conventions.

## 3. Migrate and Expand Jutsu Content

- [x] 3.1 Convert the legacy installation documentation into a polished installation page while preserving prerequisites, installation methods, source builds, and troubleshooting.
- [x] 3.2 Convert the legacy usage documentation into structured pages covering the interface, navigation, inputs, global options, command execution, interactive handoffs, and output/docs panes.
- [x] 3.3 Add optimized screenshots and an interface tour that explain the major Jutsu panes and interactions.
- [x] 3.4 Add a small set of Jutsu-focused tutorials or workflows, such as composing a command, using inputs and global options, and handling interactive or remote operations.
- [x] 3.5 Review the content for Jutsu focus, clear links, consistent terminology, and explicit avoidance of a full jj command reference.

## 4. Update Repository-Facing References

- [x] 4.1 Update README links and image references to distinguish the hosted documentation from `legacy-docs/` and point users toward the new site where appropriate.
- [x] 4.2 Search the repository for stale `docs/installation.md`, `docs/usage.md`, and `docs/images/` references and update or intentionally preserve each one.

## 5. Add GitHub Pages Deployment

- [x] 5.1 Add a dedicated GitHub Actions workflow that builds `docs/` on pushes to `main` and manual dispatch, then uploads `docs/dist/` and deploys it as the static Pages artifact with the required permissions.
- [x] 5.2 Locally run the documentation install and production build, verifying that the complete deployable site is written to `docs/dist/` and that the `/jutsu` base path is present in generated links and assets.
- [x] 5.3 Configure repository Pages to use GitHub Actions as its source and complete the first deployment.

## 6. Validate the Published Site

- [x] 6.1 Verify the deployed home page, navigation, internal links, code examples, screenshots, and installation/usage pages at `https://aliq80.github.io/jutsu/`.
- [x] 6.2 Check the terminal theme's light/dark behavior, typography, code blocks, responsive layout, and visual consistency without introducing theme overrides.
- [x] 6.3 Confirm the existing Go CI, tests, vet checks, and release workflow remain unaffected by the new documentation project.
