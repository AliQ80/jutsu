## Context

The documentation site is an Astro/Starlight project under `docs/`, configured for the `/jutsu` project-site base path. The current `docs/src/content/docs/usage.md` contains several independent topics, while the workflow pages under `docs/src/content/docs/workflows/` already provide deeper scenario-oriented explanations for command composition, inputs/global options, and interactive/remote operations. The existing `/usage/` URL is linked from the home page, README, and external visitors and must remain stable.

## Goals / Non-Goals

**Goals:**

- Make the Usage documentation scannable through a short overview and focused topic pages.
- Give Commands, Flags, Inputs, and Global Options separate canonical explanations.
- Keep the public `/usage/` route and `/jutsu` base-path behavior unchanged.
- Make the sidebar communicate a clear progression from interface orientation to command execution.
- Keep workflow pages useful as practical scenarios while linking them to canonical topic explanations.

**Non-Goals:**

- Creating a comprehensive reference for every `jj` command or flag.
- Changing Jutsu behavior, command catalog data, or screenshots beyond what is needed to support the documentation structure.
- Replacing or customizing the terminal theme.
- Introducing redirects, versioned documentation, or a new documentation site root.

## Decisions

### Use a nested Usage content hierarchy

The current Usage document will become the content for the `/usage/` overview, with focused pages beneath it:

```text
usage/
├── index.md              # overview and links
├── interface.md          # panes and focus states
├── navigation.md         # keyboard controls and focus movement
├── commands.md           # categories, commands, and subcommands
├── flags.md              # flag selection, states, conflicts, and groups
├── inputs.md             # values, fields, and validation
├── global-options.md     # global-options modal and command placement
├── execution.md          # background execution and terminal handoffs
└── output-and-docs.md    # output/docs panes, scrolling, resizing, clipboard
```

A directory-based hierarchy is preferred over a set of unrelated top-level pages because it groups the documentation in the URL, sidebar, and source tree while preserving `/usage/` as the overview slug.

### Keep Commands, Flags, Inputs, and Global Options distinct

These pages represent different stages of the user's mental model:

```text
What do I want to do?  → Commands
How should it behave?  → Flags
What values are needed? → Inputs
Which repository/context? → Global Options
```

The pages may cross-link, but each should have one canonical explanation. The Commands page covers category and subcommand selection; it does not absorb flag-state rules. The Inputs page covers values and validation; the Global Options page covers options that precede the command and their dedicated modal.

### Use the existing workflows as scenario pages

The three existing workflow pages will remain under `workflows/`, but their shared feature explanations should be shortened or linked to the relevant Usage pages. They should focus on concrete tasks rather than becoming competing reference pages. For example, the Inputs and Global Options workflow can demonstrate targeting another repository while `/usage/global-options/` explains the feature generally.

### Make the sidebar reflect learning order

The sidebar should place the Usage overview and focused pages in a practical order:

1. Interface
2. Navigation
3. Commands
4. Flags
5. Inputs
6. Global Options
7. Running Commands
8. Output & Docs

The existing workflows remain a separate group below the Usage topics. In-page links should use the repository's existing base-aware `/jutsu/.../` convention.

### Preserve the existing theme and route contract

The Starlight terminal theme, Astro base configuration, and deployment workflow remain unchanged. The implementation must retain the `/usage/` route and ensure generated links and assets resolve under `/jutsu/`.

## Risks / Trade-offs

- **[Too many small pages may feel fragmented]** → Keep `/usage/` as a useful overview, give every focused page a clear purpose, and provide previous/next or related-topic links.
- **[Workflow and reference content may drift]** → Establish one canonical feature page and revise workflows to link to it instead of repeating detailed mechanics.
- **[Moving `usage.md` can accidentally change its route]** → Build the site and inspect the generated output to confirm `/usage/index.html` remains available.
- **[Base-path links may break during page moves]** → Preserve explicit `/jutsu/` links and validate the production build before deployment.
- **[Navigation becomes too tall]** → Use one grouped sidebar section for Usage and keep tutorial scenarios in their existing separate group.

## Migration Plan

1. Move the current Usage content into the Usage overview and reduce it to orientation plus links.
2. Create the eight focused Usage pages, migrating each relevant section and adding cross-links where topics intersect.
3. Review the existing workflow pages, remove duplicated reference material where appropriate, and link to the canonical Usage pages.
4. Update the Starlight sidebar and home-page/README references where they should point to focused topics.
5. Run the documentation production build and verify the generated `/usage/` route, focused routes, navigation, and internal links under `/jutsu/`.
6. If the structure is rejected, restore the previous single-page content while retaining the existing theme and deployment configuration; no runtime rollback is needed.
