## 1. Shared box geometry and styles

- [x] 1.1 Add shared title-box dimensions and frame rendering with a single divider, proper border junctions, centered title text, and bounded narrow-width calculations.
- [x] 1.2 Define title and border state styles in `styles.go`, matching existing pane typography and focused/unfocused presentation.

## 2. Integrate input and command bars

- [x] 2.1 Render INPUTS beside the fields at the existing height; update field widths in `layoutViewports` for the title/divider while preserving the textinput overflow margin and validation flash.
- [x] 2.2 Render COMMAND beside the final command at the existing height; wrap and center each command line within a symmetric safe region about the full bar's midpoint.
- [x] 2.3 Verify shared command-bar rendering in normal, output-enlarged, and docs-enlarged views, and retain existing input visibility and navigation behavior.

## 3. Verify layout and behavior

- [x] 3.1 Add focused rendering regression coverage for equal title widths, bar heights, divider bounds, full-bar centering (including wide characters), long command wrapping, input scrolling, and narrow-width geometry.
- [x] 3.2 Run `go test ./...` and `go vet ./...`; inspect focused/unfocused bars and input editing in the TUI, confirming the help bar remains visible; verify validation styling with a rendering regression test.

## Verification notes

- Full Go test suite and vet passed.
- Live tuios check confirmed INPUTS/COMMAND titles, input editing, command focus, enlarged docs, and visible help bar. Automated frame coverage also checks enlarged output.
- Automated regression coverage verifies red validation styling and shared thick title/content junctions, input scrolling, narrow widths, wrapped commands, and full-bar centering including wide characters.
