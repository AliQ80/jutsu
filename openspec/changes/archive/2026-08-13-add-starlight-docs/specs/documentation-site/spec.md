## Purpose

Provide a polished, publicly accessible documentation site that helps users install, understand, and use Jutsu without attempting to replace the official jj command reference.

## ADDED Requirements

### Requirement: Published documentation site

The project SHALL publish a static documentation site at `https://aliq80.github.io/jutsu/` with working navigation, internal links, code examples, and responsive rendering.

#### Scenario: Visitor opens the documentation site

- **WHEN** a visitor navigates to `https://aliq80.github.io/jutsu/`
- **THEN** the site loads its Jutsu documentation home page and its assets and internal links resolve under the `/jutsu/` project-site path

#### Scenario: Visitor navigates between documentation pages

- **WHEN** a visitor selects a documentation page from the navigation or an in-page link
- **THEN** the requested page opens without requiring repository-relative paths or exposing the local `docs/` directory structure

### Requirement: Production build artifact

The documentation production build SHALL write the complete static website to `docs/dist/`, and that directory SHALL be the deployable artifact consumed by GitHub Pages.

#### Scenario: Maintainer builds the documentation site

- **WHEN** the production documentation build completes successfully
- **THEN** `docs/dist/` contains the generated home page, documentation pages, assets, and navigation needed to serve the site independently

### Requirement: Jutsu-focused documentation content

The site SHALL publish the existing installation and usage guidance and SHALL add polished explanations, screenshots, and selected tutorials or workflows that describe using Jutsu.

#### Scenario: User looks for installation guidance

- **WHEN** a visitor opens the installation documentation
- **THEN** the page contains the supported prerequisites, installation methods, source-build guidance, and troubleshooting information from the existing documentation

#### Scenario: User looks for usage guidance

- **WHEN** a visitor opens the usage documentation
- **THEN** the page explains Jutsu's interface, navigation, inputs, global options, command execution, interactive handoffs, and output/docs panes

#### Scenario: User follows a visual workflow

- **WHEN** a visitor opens a tutorial or workflow page
- **THEN** the page presents a concrete Jutsu task with explanatory text and relevant screenshots or other visual guidance

### Requirement: Legacy documentation remains available during migration

The repository SHALL retain the current Markdown documentation and its supporting assets under `legacy-docs/` while the new site is being established.

#### Scenario: Maintainer compares migrated content with the source

- **WHEN** a maintainer inspects the repository during the migration period
- **THEN** the original installation and usage documents and their existing image assets remain available under `legacy-docs/`

### Requirement: Terminal theme presentation

The documentation site SHALL use the selected terminal-themed Starlight presentation without replacing it with a project-specific visual theme.

#### Scenario: Visitor views the documentation site

- **WHEN** a visitor views the home page or a documentation page
- **THEN** the terminal theme's visual system, typography, code presentation, navigation styling, and light/dark behavior are used consistently

### Requirement: Automated GitHub Pages publication

The project SHALL build the documentation site and publish the generated static output through GitHub Pages when changes are pushed to the production branch, while also supporting a manually triggered deployment.

#### Scenario: Documentation change reaches the production branch

- **WHEN** a documentation-site change is pushed to `main`
- **THEN** GitHub Actions builds the site, uploads `docs/dist/`, and deploys that artifact to the configured GitHub Pages project site

#### Scenario: Maintainer manually starts a deployment

- **WHEN** a maintainer manually dispatches the documentation deployment workflow
- **THEN** the same build and deployment process runs without requiring a separate deployment branch or personal access token
