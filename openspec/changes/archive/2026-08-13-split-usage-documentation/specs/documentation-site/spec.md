## MODIFIED Requirements

### Requirement: Published documentation site

The project SHALL publish a static documentation site at `https://aliq80.github.io/jutsu/` with working navigation, internal links, code examples, and responsive rendering. The Usage Guide SHALL remain available at `/usage/` as an overview entry point to focused Usage pages.

#### Scenario: Visitor opens the documentation site

- **WHEN** a visitor navigates to `https://aliq80.github.io/jutsu/`
- **THEN** the site loads its Jutsu documentation home page and its assets and internal links resolve under the `/jutsu/` project-site path

#### Scenario: Visitor navigates between documentation pages

- **WHEN** a visitor selects a documentation page from the navigation or an in-page link
- **THEN** the requested page opens without requiring repository-relative paths or exposing the local `docs/` directory structure

#### Scenario: Visitor opens the Usage overview

- **WHEN** a visitor navigates to `/usage/`
- **THEN** the site presents a concise Usage overview with links to the focused pages covering the interface, navigation, commands, flags, inputs, global options, command execution, and output/docs

#### Scenario: Visitor opens a focused Usage page

- **WHEN** a visitor selects a focused Usage topic from the sidebar or Usage overview
- **THEN** the topic opens at a stable, base-aware URL under `/usage/` and provides links to related Usage topics or relevant workflows

### Requirement: Jutsu-focused documentation content

The site SHALL publish the existing installation and usage guidance and SHALL add polished explanations, screenshots, and selected tutorials or workflows that describe using Jutsu. Usage guidance SHALL be organized into focused pages so that Commands, Flags, Inputs, and Global Options are explained as distinct concepts.

#### Scenario: User looks for installation guidance

- **WHEN** a visitor opens the installation documentation
- **THEN** the page contains the supported prerequisites, installation methods, source-build guidance, and troubleshooting information from the existing documentation

#### Scenario: User looks for usage guidance

- **WHEN** a visitor opens the usage overview or a focused Usage page
- **THEN** the site provides explanations for Jutsu's interface, navigation, command and subcommand selection, flag states, input values and validation, global options, command execution and interactive handoffs, and output/docs panes across the focused pages

#### Scenario: User distinguishes command composition concepts

- **WHEN** a visitor reads the focused Usage documentation
- **THEN** Commands explain what operation to perform, Flags explain how the operation is configured, Inputs explain values supplied to the command, and Global Options explain the repository or execution context that precedes the command

#### Scenario: User follows a visual workflow

- **WHEN** a visitor opens a tutorial or workflow page
- **THEN** the page presents a concrete Jutsu task with explanatory text and relevant screenshots or other visual guidance
