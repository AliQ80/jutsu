## 1. Restructure Usage content

- [x] 1.1 Move the current Usage content into a directory-based Usage overview that remains available at `/usage/`, reducing it to orientation, scope, and links to focused topics.
- [x] 1.2 Create the Interface page covering panes, focus states, layout, and persistent selection indicators.
- [x] 1.3 Create the Navigation page covering keyboard controls, horizontal focus movement, pane shortcuts, and quitting.
- [x] 1.4 Create the Commands page covering categories, command selection, subcommands, and the command-preview mental model.
- [x] 1.5 Create the Flags page covering optional flags, mandatory flags, conflicts, required groups, and flag indicators.
- [x] 1.6 Create the Inputs page covering command/flag values, field navigation, required-field validation, and the validation flash.
- [x] 1.7 Create the Global Options page covering the modal, options that precede commands, value entry, and pinned indicators.
- [x] 1.8 Create the Running Commands page covering background execution, standalone terminal handoffs, and multiplexer handoffs.
- [x] 1.9 Create the Output and Docs page covering pane navigation, scrolling, enlargement, horizontal panning, and clipboard copying.

## 2. Reconcile workflows and cross-links

- [x] 2.1 Review the command-composition workflow and link its general composer and flag explanations to the canonical Commands and Flags pages while retaining its concrete walkthrough.
- [x] 2.2 Review the inputs/global-options workflow and link its general mechanics to the canonical Inputs and Global Options pages while retaining its practical scenario.
- [x] 2.3 Review the interactive/remote-operations workflow and link its execution and handoff explanations to the canonical Running Commands page while retaining its remote-operation scenarios.
- [x] 2.4 Add related-topic links between focused Usage pages and relevant workflows using base-aware `/jutsu/` URLs.

## 3. Update site navigation and references

- [x] 3.1 Update the Starlight sidebar with a Usage group ordered from interface orientation through output/docs, followed by the existing workflow group.
- [x] 3.2 Update the home page and other documentation references so the Usage overview and focused topics are linked consistently without breaking `/usage/`.
- [x] 3.3 Audit moved-page links, image references, and asset paths for the configured `/jutsu` base path.

## 4. Verify the documentation site

- [x] 4.1 Run the production documentation build from `docs/` and resolve any content, route, or link errors.
- [x] 4.2 Inspect the generated output to confirm `/usage/` and every focused Usage route are present under `docs/dist/`.
- [x] 4.3 Verify sidebar navigation, in-page links, code examples, screenshots, and responsive rendering in the built site preview.
