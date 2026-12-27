package main

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

// Fixed pane widths sized to their longest content (content + 4 for border/padding).
const (
	catPaneW  = 19 // "CATEGORIES" title (10) + scroll-arrow prefix/suffix (2+2) + 1 margin
	cmdPaneW  = 22 // "simplify-parents" = 16
	subPaneW  = 22 // "completion bash" = 15
	flagPaneW = 22 // full name visible in docs box on hover

	scrollbarW    = 1 // column reserved for the output/docs viewport scroll indicator
	scrollbarGapW = 1 // blank column separating content from the scroll indicator
)

func (m mainModel) getLayoutWidths() (int, int) {
	leftWidth := catPaneW + cmdPaneW + subPaneW + flagPaneW
	return leftWidth, m.width - leftWidth
}

func (m mainModel) View() tea.View {
	if m.width == 0 || m.height == 0 {
		return tea.NewView("Loading...")
	}

	if m.globalFlagsModalOpen {
		content := m.renderOnBackdrop(m.renderGlobalFlagsModal())
		v := tea.NewView(content)
		v.AltScreen = true
		v.MouseMode = tea.MouseModeCellMotion
		return v
	}

	if m.hostKeyModalOpen {
		content := m.renderOnBackdrop(m.renderHostKeyModal())
		v := tea.NewView(content)
		v.AltScreen = true
		return v
	}

	if m.authModalOpen {
		content := m.renderOnBackdrop(m.renderAuthModal())
		v := tea.NewView(content)
		v.AltScreen = true
		return v
	}

	if m.aboutModalOpen {
		content := m.renderOnBackdrop(m.renderAboutModal())
		v := tea.NewView(content)
		v.AltScreen = true
		v.MouseMode = tea.MouseModeCellMotion
		return v
	}
	if m.sortKeyPickerOpen {
		content := m.renderOnBackdrop(m.renderSortKeyPickerModal())
		v := tea.NewView(content)
		v.AltScreen = true
		v.MouseMode = tea.MouseModeCellMotion
		return v
	}

	content := m.renderContentFrame()
	v := tea.NewView(content)
	v.AltScreen = true
	v.MouseMode = tea.MouseModeCellMotion
	return v
}

// renderContentFrame selects between the output-enlarged, docs-enlarged, and
// ordinary composer+output layouts based on m's enlarged-pane state. It's the
// single source of truth for that selection, used by both the live View() and
// renderOnBackdrop(), so a modal opened while a pane is enlarged shows that
// same enlarged layout behind it.
func (m mainModel) renderContentFrame() string {
	if m.outputEnlargedActive() {
		height := m.height - 6 - m.frameUpdateRowHeight() // 5 cmdBar + 1 helpBar, minus the update row when shown
		rightPane := m.renderRightPane(m.width, height)
		cmdBar := m.renderCommandBar(m.width)
		helpBar := m.renderHelpBar(m.width)
		parts := []string{rightPane, cmdBar}
		if row := m.renderUpdateRow(); row != "" {
			parts = append(parts, row)
		}
		parts = append(parts, helpBar)
		return lipgloss.JoinVertical(lipgloss.Left, parts...)
	}

	if m.docsEnlargedActive() {
		height := m.height - 6 - m.frameUpdateRowHeight()
		height = max(height, 6)
		docsPane := m.renderDescriptionBar(m.width, height)
		cmdBar := m.renderCommandBar(m.width)
		helpBar := m.renderHelpBar(m.width)
		parts := []string{docsPane, cmdBar}
		if row := m.renderUpdateRow(); row != "" {
			parts = append(parts, row)
		}
		parts = append(parts, helpBar)
		return lipgloss.JoinVertical(lipgloss.Left, parts...)
	}

	return m.renderMainFrame()
}

// renderMainFrame renders the ordinary composer + output + command bar + help bar frame.
func (m mainModel) renderMainFrame() string {
	leftWidth, rightWidth := m.getLayoutWidths()

	combined := m.getActiveCombined()
	composerH, docsTop, outputHeight := m.paneRows()
	actualInputsHeight := docsTop - composerH
	descBarH := outputHeight - docsTop

	// Composer → inputs → docs; docs is last and takes whatever height is left.
	composerSection := m.renderLeftPane(composerH)
	leftColumn := composerSection
	if actualInputsHeight > 0 {
		inputsPane := m.renderInputPanes(leftWidth, actualInputsHeight, combined)
		leftColumn = lipgloss.JoinVertical(lipgloss.Left, leftColumn, inputsPane)
	}
	if descBarH >= 3 {
		descBar := m.renderDescriptionBar(leftWidth, descBarH)
		leftColumn = lipgloss.JoinVertical(lipgloss.Left, leftColumn, descBar)
	}

	rightPane := m.renderRightPane(rightWidth, outputHeight)
	topSection := lipgloss.JoinHorizontal(lipgloss.Top, leftColumn, rightPane)

	cmdBar := m.renderCommandBar(m.width)
	helpBar := m.renderHelpBar(m.width)

	topSection = strings.TrimRight(topSection, "\n")
	parts := []string{topSection, cmdBar}
	if row := m.renderUpdateRow(); row != "" {
		parts = append(parts, row)
	}
	parts = append(parts, helpBar)
	return lipgloss.JoinVertical(lipgloss.Left, parts...)
}

// renderOnBackdrop centers modal on top of the frozen pre-modal app frame
// (m.backdrop), reflowed at the current terminal size. Falling back to a live
// render if no snapshot was captured keeps this safe to call unconditionally.
func (m mainModel) renderOnBackdrop(modal string) string {
	frame := m
	if m.backdrop != nil {
		frame = *m.backdrop
		frame.width, frame.height = m.width, m.height
		frame.layoutViewports()
	}
	bg := dimBackdrop(frame.renderContentFrame())

	modalW, modalH := lipgloss.Width(modal), lipgloss.Height(modal)
	x := (m.width - modalW) / 2
	y := (m.height - modalH) / 2
	return overlay(bg, modal, x, y)
}

// dimBackdrop preserves the app's existing ANSI styling while muting its
// truecolor foreground/background values toward the base background. This
// keeps the backdrop recognizable without allowing its colors to compete with
// the modal. Non-truecolor sequences are left intact for terminal fallback.
func dimBackdrop(s string) string {
	var out strings.Builder
	foregroundSet := false
	for i := 0; i < len(s); {
		if s[i] == '\x1b' && i+1 < len(s) && s[i+1] == '[' {
			end := i + 2
			for end < len(s) && (s[end] < '@' || s[end] > '~') {
				end++
			}
			if end < len(s) {
				seq := s[i : end+1]
				if s[end] == 'm' {
					seq = dimSGR(seq)
					foregroundSet = updateForegroundState(seq, foregroundSet)
				}
				out.WriteString(seq)
				i = end + 1
				continue
			}
		}

		start := i
		for i < len(s) && s[i] != '\x1b' {
			i++
		}
		if start == i {
			out.WriteByte(s[i])
			i++
			continue
		}
		text := s[start:i]
		if foregroundSet {
			out.WriteString(text)
		} else {
			out.WriteString("\x1b[38;2;108;112;134m")
			out.WriteString(text)
			out.WriteString("\x1b[39m")
		}
	}
	return out.String()
}

func updateForegroundState(seq string, foregroundSet bool) bool {
	for part := range strings.SplitSeq(seq[2:len(seq)-1], ";") {
		if part == "" {
			foregroundSet = false
			continue
		}
		code, err := strconv.Atoi(part)
		if err != nil {
			continue
		}
		switch {
		case code == 0 || code == 39:
			foregroundSet = false
		case code == 38 || code >= 30 && code <= 37 || code >= 90 && code <= 97:
			foregroundSet = true
		}
	}
	return foregroundSet
}

func dimSGR(seq string) string {
	parts := strings.Split(seq[2:len(seq)-1], ";")
	for i := 0; i+4 < len(parts); i++ {
		if parts[i] != "38" && parts[i] != "48" || parts[i+1] != "2" {
			continue
		}
		r, errR := strconv.Atoi(parts[i+2])
		g, errG := strconv.Atoi(parts[i+3])
		b, errB := strconv.Atoi(parts[i+4])
		if errR != nil || errG != nil || errB != nil {
			continue
		}
		parts[i+2] = strconv.Itoa(dimColorChannel(r))
		parts[i+3] = strconv.Itoa(dimColorChannel(g))
		parts[i+4] = strconv.Itoa(dimColorChannel(b))
		i += 4
	}
	return "\x1b[" + strings.Join(parts, ";") + "m"
}

func dimColorChannel(channel int) int {
	const dimFactor = 0.45
	const base = 30
	return int(float64(base) + float64(channel-base)*dimFactor)
}

// overlay composites fg on top of bg at the given top-left cell coordinates.
// It's ANSI-aware: each fg line replaces only the columns of the matching bg
// line that it covers, leaving the rest of that line's content and styling
// untouched, so the frozen backdrop shows through around the modal box.
//
// x/y may be negative and fg may be larger than bg in either dimension (an
// oversized modal, or one nudged/measured past the terminal edge) — every
// case is clipped to bg's actual bounds rather than assumed in-range, so a
// caller's arithmetic mistake degrades to a clipped modal instead of a
// panic or corrupted line.
func overlay(bg, fg string, x, y int) string {
	bgLines := strings.Split(bg, "\n")
	fgLines := strings.Split(fg, "\n")

	for i, fgLine := range fgLines {
		row := y + i
		if row < 0 || row >= len(bgLines) {
			continue
		}

		fgW := lipgloss.Width(fgLine)
		col := x

		// Clip a line that starts left of column 0 (negative x, or a modal
		// wider than the terminal centered with a negative offset).
		if col < 0 {
			if -col >= fgW {
				continue
			}
			fgLine = ansi.Cut(fgLine, -col, fgW)
			fgW = lipgloss.Width(fgLine)
			col = 0
		}

		bgLine := bgLines[row]
		bgW := lipgloss.Width(bgLine)
		if col >= bgW {
			continue
		}

		// Clip the right edge for an oversized modal or one that runs past
		// bg's width. ansi.Cut is grapheme/wide-character aware, so this
		// never splits a double-width cell (e.g. wide Unicode) in half.
		if col+fgW > bgW {
			fgLine = ansi.Cut(fgLine, 0, bgW-col)
			fgW = bgW - col
		}

		left := ansi.Cut(bgLine, 0, col)
		right := ansi.Cut(bgLine, col+fgW, bgW)
		bgLines[row] = left + fgLine + right
	}
	return strings.Join(bgLines, "\n")
}

func hasRequiredArgs(args []Arg) bool {
	for _, a := range args {
		if a.Required {
			return true
		}
	}
	return false
}

// argsMarker returns the list-pane suffix hinting at positional args: "<…>" when at
// least one is required, "[…]" when only optional ones exist, "" when there are none.
func argsMarker(args []Arg) string {
	if hasRequiredArgs(args) {
		return " <…>"
	}
	if len(args) > 0 {
		return " […]"
	}
	return ""
}

func (m mainModel) renderLeftPane(height int) string {
	return lipgloss.JoinHorizontal(lipgloss.Top,
		m.renderPane(0, "CATEGORIES", catPaneW, height),
		m.renderPane(1, "COMMANDS", cmdPaneW, height),
		m.renderPane(2, "SUB-CMDS", subPaneW, height),
		m.renderPane(3, "FLAGS", flagPaneW, height),
	)
}

func (m mainModel) renderPane(paneIdx int, title string, width, height int) string {
	var items []string
	var selectedIdx int

	// Rows the pinned global-flag header occupies in the FLAGS pane (0 elsewhere).
	stickyN := 0
	if paneIdx == focusFlags {
		stickyN = m.stickyGlobalCount()
	}

	switch paneIdx {
	case focusCategories:
		for _, cat := range m.categories {
			items = append(items, cat.Name)
		}
		selectedIdx = m.catIdx
	case focusCommands:
		cmds := m.currentCommands()
		for _, cmd := range cmds {
			label := cmd.Name + argsMarker(cmd.Args)
			items = append(items, label)
		}
		selectedIdx = m.cmdIdx
	case focusSubcmds:
		for _, sub := range m.currentSubCommands() {
			label := sub.Name + argsMarker(sub.Args)
			items = append(items, label)
		}
		selectedIdx = m.subIdx
	case focusFlags:
		// Selected global options render as pinned display-only rows above
		// the command's own flags. When more are selected than stickyN
		// allows, the last pinned row summarizes the remainder.
		var globalNames []string
		for _, gf := range m.globalFlags {
			if gf.Selected {
				globalNames = append(globalNames, gf.Name)
			}
		}
		if stickyN >= len(globalNames) {
			for _, n := range globalNames {
				items = append(items, "◆ "+n)
			}
		} else if stickyN > 0 {
			for _, n := range globalNames[:stickyN-1] {
				items = append(items, "◆ "+n)
			}
			items = append(items, fmt.Sprintf("◆ +%d more", len(globalNames)-(stickyN-1)))
		}
		flags := m.currentFlags()
		// No cursor row unless the command has flags of its own — otherwise
		// the default selectedIdx (0) collides with the first pinned row.
		selectedIdx = -1
		if len(flags) > 0 {
			group := m.currentRequiredFlagGroup()
			groupUnsatisfied := m.requiredFlagGroupUnsatisfied()
			for _, f := range flags {
				check := "[ ]"
				if f.Mandatory {
					check = "[*]" // locked-on, cannot be deselected
				} else if f.Selected {
					check = "[x]"
				} else if isConflicted(f, flags) {
					check = "[-]" // blocked by a conflicting selection
				}
				label := fmt.Sprintf("%s %s", check, f.Name)
				if groupUnsatisfied && slices.Contains(group, f.Value) {
					label += " *" // one of these is required
				}
				items = append(items, label)
			}
			selectedIdx = stickyN + m.flagIdx
		}
	}

	contentHeight := height - 4 // 3 for title box, 1 for bottom border
	contentHeight = max(contentHeight, 1)

	// Scroll offset is maintained in the model so the cursor moves freely
	// within the visible window and the list only scrolls at the edges.
	scrollOffset := 0
	switch paneIdx {
	case focusCategories:
		scrollOffset = m.catScroll
	case focusCommands:
		scrollOffset = m.cmdScroll
	case focusSubcmds:
		scrollOffset = m.subScroll
	case focusFlags:
		scrollOffset = m.flagScroll
	}

	isFocused := m.focusPane == paneIdx
	var content strings.Builder
	for i := 0; i < contentHeight; i++ {
		if i > 0 {
			content.WriteString("\n")
		}
		itemIdx := i + scrollOffset
		// FLAGS pane: the first stickyN screen rows are the pinned global
		// header — always shown, never scrolled — so they map to items[0:stickyN]
		// regardless of flagScroll. Rows below scroll the command flags as usual.
		if i < stickyN {
			itemIdx = i
		}
		if itemIdx < len(items) {
			if itemIdx == selectedIdx {
				if paneIdx == focusFlags {
					flags := m.currentFlags()
					if fi := itemIdx - stickyN; fi >= 0 && fi < len(flags) {
						f := flags[fi]
						switch {
						case f.Mandatory:
							content.WriteString(flagMandatoryStyle.Render(truncateItem(items[itemIdx], width)))
						case !isFocused:
							// Unfocused flags pane: cursor position has no special highlight;
							// render the flag's own state so it blends with other flags.
							if f.Selected {
								content.WriteString(activeSelectionStyle.Render(truncateItem(items[itemIdx], width)))
							} else if isConflicted(f, flags) {
								content.WriteString(flagConflictedStyle.Render(truncateItem(items[itemIdx], width)))
							} else if isRequiredGroupFlag(m, f) {
								content.WriteString(flagRequiredStyle.Render(truncateItem(items[itemIdx], width)))
							} else {
								content.WriteString(flagUnselectedStyle.Render(truncateItem(items[itemIdx], width)))
							}
						case isConflicted(f, flags):
							content.WriteString(flagConflictedFocusedStyle.Render(truncateItem(items[itemIdx], width)))
						case isRequiredGroupFlag(m, f):
							content.WriteString(flagRequiredFocusedStyle.Render(truncateItem(items[itemIdx], width)))
						default:
							content.WriteString(selectedItemStyle.Render(truncateItem(items[itemIdx], width)))
						}
					}
				} else {
					if isFocused {
						content.WriteString(selectedItemStyle.Render(truncateItem(items[itemIdx], width)))
					} else {
						content.WriteString(activeSelectionStyle.Render(truncateItem(items[itemIdx], width)))
					}
				}
			} else {
				if paneIdx == focusFlags && itemIdx < stickyN {
					content.WriteString(flagGlobalStyle.Render(truncateItem(items[itemIdx], width)))
				} else if fi := itemIdx - stickyN; paneIdx == focusFlags && fi < len(m.currentFlags()) {
					flags := m.currentFlags()
					if flags[fi].Mandatory {
						content.WriteString(flagMandatoryStyle.Render(truncateItem(items[itemIdx], width)))
					} else if flags[fi].Selected {
						// ponytail: was flagSelectedStyle (colorText) — now activeSelectionStyle (sapphire+bold) for visual consistency with unfocused-pane selections.
						content.WriteString(activeSelectionStyle.Render(truncateItem(items[itemIdx], width)))
					} else if isConflicted(flags[fi], flags) {
						content.WriteString(flagConflictedStyle.Render(truncateItem(items[itemIdx], width)))
					} else if isRequiredGroupFlag(m, flags[fi]) {
						content.WriteString(flagRequiredStyle.Render(truncateItem(items[itemIdx], width)))
					} else {
						content.WriteString(flagUnselectedStyle.Render(truncateItem(items[itemIdx], width)))
					}
				} else {
					content.WriteString(normalItemStyle.Render(truncateItem(items[itemIdx], width)))
				}
			}
		}
	}

	contentStr := content.String()
	lines := strings.Split(contentStr, "\n")
	for len(lines) < contentHeight {
		lines = append(lines, "")
	}
	contentStr = strings.Join(lines, "\n")

	var tStyle, cStyle lipgloss.Style
	if m.focusPane == paneIdx {
		tStyle = activeTitleBorderStyle
		cStyle = activeContentBorderStyle
	} else {
		tStyle = inactiveTitleBorderStyle
		cStyle = inactiveContentBorderStyle
	}
	if paneIdx == focusFlags && m.validationFlash && m.requiredFlagGroupUnsatisfied() {
		tStyle = tStyle.BorderForeground(colorRed)
		cStyle = cStyle.BorderForeground(colorRed)
	}

	hasAbove := scrollOffset > 0
	hasBelow := scrollOffset+contentHeight < len(items)
	prefix, suffix := "", ""
	if hasAbove {
		prefix = dimItemStyle.Render("▲") + " "
	} else if hasBelow {
		prefix = "  " // balance the ▼ suffix
	}
	if hasBelow {
		suffix = " " + dimItemStyle.Render("▼")
	} else if hasAbove {
		suffix = "  " // balance the ▲ prefix
	}
	titleBox := tStyle.Width(width).Align(lipgloss.Center).Render(prefix + headerStyle.Render(title) + suffix)
	contentBox := cStyle.Width(width).Height(height - 3).Render(contentStr)

	return lipgloss.JoinVertical(lipgloss.Left, titleBox, contentBox)
}

func (m mainModel) renderRightPane(width, height int) string {
	var tStyle, cStyle lipgloss.Style
	if m.focusPane == focusOutput {
		tStyle = activeTitleBorderStyle
		cStyle = activeContentBorderStyle
	} else {
		tStyle = inactiveTitleBorderStyle
		cStyle = inactiveContentBorderStyle
	}

	// Keep this local viewport in lockstep with layoutViewports().
	outputW, outputH := m.outputViewportDims(width, height)
	m.output.SetWidth(outputW)
	m.output.SetHeight(outputH)
	m.output.SetXOffset(m.output.XOffset()) // re-clamp after width change

	var outputContent string
	if m.running {
		outputContent = m.spinner.View() + runningStyle.Render(" Executing command...")
	} else {
		outputContent = m.output.View()
	}

	lines := strings.Split(outputContent, "\n")
	for len(lines) < outputH {
		lines = append(lines, "")
	}
	if len(lines) > outputH {
		lines = lines[:outputH]
	}

	content := strings.Join(lines, "\n")

	total, visible := m.output.TotalLineCount(), m.output.VisibleLineCount()
	if m.running {
		total, visible = 0, 0 // metrics are stale mid-exec; show a blank column instead
	}
	vertical := renderScrollbar(outputH, total, visible, m.output.YOffset(), scrollbarThumbStyle)
	content = lipgloss.JoinHorizontal(lipgloss.Top, content, blankColumn(outputH), vertical)
	if m.outputWidth() > outputW {
		horizontal := renderHorizontalScrollbar(outputW, m.outputWidth(), outputW, m.output.XOffset(), scrollbarThumbStyle)
		content += "\n" + lipgloss.JoinHorizontal(lipgloss.Top, horizontal, " ", " ")
	}

	title := "OUTPUT"
	if m.outputEnlargedActive() {
		title = "OUTPUT (ENLARGED)"
	}
	// The side borders and padding use four columns.
	title = ansi.Truncate(title, max(0, width-4), "")
	titleBox := tStyle.Width(width).Align(lipgloss.Center).Render(headerStyle.Render(title))
	content = outputClipStyle.MaxWidth(max(1, width-4)).Render(content)
	contentBox := cStyle.Width(width).Height(height - 3).Render(content)

	return lipgloss.JoinVertical(lipgloss.Left, titleBox, contentBox)
}

func (m mainModel) renderDescriptionBar(width, height int) string {
	var tStyle, cStyle lipgloss.Style
	if m.focusPane == focusDocs {
		tStyle = activeTitleBorderStyle
		cStyle = activeContentBorderStyle
	} else {
		tStyle = inactiveTitleBorderStyle
		cStyle = inactiveContentBorderStyle
	}

	title := "DOCS"
	if m.docsEnlargedActive() {
		title = "DOCS (ENLARGED)"
	}
	titleBox := tStyle.Width(width).Align(lipgloss.Center).Render(headerStyle.Render(title))

	// Size the local docs viewport for this render.
	docsW, docsH := docsContentDims(width, height)
	m.docs.SetWidth(docsW)
	m.docs.SetHeight(docsH)
	scrollbar := renderScrollbar(docsH, m.docs.TotalLineCount(), m.docs.VisibleLineCount(), m.docs.YOffset(), scrollbarThumbStyle)
	docsContent := lipgloss.JoinHorizontal(lipgloss.Top, m.docs.View(), blankColumn(docsH), scrollbar)
	contentBox := cStyle.Width(width).Height(height - 3).Render(docsContent)

	return lipgloss.JoinVertical(lipgloss.Left, titleBox, contentBox)
}

func (m mainModel) renderCommandBar(width int) string {
	// Show the word form (long name, or a shorter word alias) in the bar;
	// the shortest form (short flags, command aliases) is what gets executed.
	cmdDisplay := m.inv.long
	if cmdDisplay == "" {
		cmdDisplay = m.inv.short
	}
	if cmdDisplay == "" {
		cmdDisplay = "jj"
	}

	// Equal left/right insets keep the command centered on the full bar.
	titleW, bodyW := barWidths(width)
	inset := titleW + 1
	safeW := max(1, bodyW-2-inset)
	wrapped := lipgloss.Wrap(cmdDisplay, safeW, "")
	lines := strings.Split(wrapped, "\n")
	for i, line := range lines {
		lines[i] = " " + commandTextStyle.Render(lipgloss.PlaceHorizontal(safeW, lipgloss.Center, strings.TrimSpace(line)))
	}
	if len(lines) == 1 {
		lines = []string{"", lines[0], ""}
	}
	border, style := barFrameStyle(m.focusPane == focusCmdBar, true, false)
	return renderTitledBar("COMMAND", width, 5, lines, border, style)
}

func (m mainModel) renderVersionBadge() string {
	switch classifyJJVersion(m.jjVersion) {
	case jjWorks:
		return versionGreenStyle.Render("●")
	case jjOlder, jjNewer:
		return versionRedStyle.Render("▲")
	default:
		return helpDescStyle.Render("●")
	}
}

// updateRowText returns the status-row text that fits the given terminal
// width, or "" when no safe variant fits. The full and compact forms are
// chosen by width BEFORE any fixed-width style is applied, so Lip Gloss never
// word-wraps the row and the frame height stays fixed. An empty latestReleaseVersion
// (no detected update) also yields "".
func (m mainModel) updateRowText(width int) string {
	if m.latestReleaseVersion == "" {
		return ""
	}
	full := fmt.Sprintf("↑ Jutsu %s is available — press ? for details", m.latestReleaseVersion)
	compact := fmt.Sprintf("↑ Jutsu %s available (? for details)", m.latestReleaseVersion)
	if lipgloss.Width(full) <= width {
		return full
	}
	if lipgloss.Width(compact) <= width {
		return compact
	}
	return ""
}

// frameUpdateRowHeight is 1 when the update status row is shown, else 0. The
// content panes yield exactly this many rows to it, and the row is only ever
// added to the frame when it is non-empty — so the normal frame is unchanged
// when no update exists or the row can't fit.
func (m mainModel) frameUpdateRowHeight() int {
	if m.updateRowText(m.width) != "" {
		return 1
	}
	return 0
}

// renderUpdateRow renders the persistent update status row spanning the full
// terminal width, or "" when it should be omitted. The text is selected to fit
// width first (see updateRowText), then a fixed-width style pads to the full
// width with the row's background — no wrapping, because the content already
// fits.
func (m mainModel) renderUpdateRow() string {
	text := m.updateRowText(m.width)
	if text == "" {
		return ""
	}
	return updateRowStyle.Width(m.width).Render(text)
}

// shortenFolderName leaves a name whole when it fits, or keeps both ends.
func shortenFolderName(name string, cells int) string {
	width := lipgloss.Width(name)
	if width <= cells {
		return name
	}
	if cells < 7 {
		return ""
	}
	left := ansi.Truncate(name, cells/2, "") + "…"
	// TruncateLeft keeps a wide grapheme that straddles the cut.
	for skip := width - (cells-1)/2; skip < width; skip++ {
		shortened := left + ansi.TruncateLeft(name, skip, "")
		if lipgloss.Width(shortened) <= cells {
			return shortened
		}
	}
	return ""
}

func (m mainModel) renderHelpBar(width int) string {
	type entry struct{ key, desc string }

	var entries, contextual []entry
	// Base entries depend on focus pane.
	switch m.focusPane {
	case focusOutput:
		entries = []entry{{"O", "enlarge"}, {"c", "copy"}, {"tab", "command"}, {"esc", "compose"}, {"g", "global"}, {"?", "about"}, {"q", "quit"}}
	case focusDocs:
		entries = []entry{{"D", "enlarge"}, {"c", "copy"}, {"tab", "command"}, {"esc", "compose"}, {"g", "global"}, {"?", "about"}, {"q", "quit"}}
	case focusCmdBar:
		entries = []entry{{"enter", "execute"}, {"c", "copy"}, {"esc", "compose"}, {"g", "global"}, {"?", "about"}, {"q", "quit"}}
	case focusInputs:
		entries = []entry{{"enter", "next"}, {"tab", "command"}, {"esc", "compose"}}
	default: // composer panes 0-3
		entries = []entry{{"d/D", "docs"}, {"o/O", "output"}, {"tab", "command"}, {"g", "global"}, {"?", "about"}, {"q", "quit"}}
	}

	// Append picker hint when a SORT_KEY input is focused.
	if m.focusPane == focusInputs {
		combined := m.getActiveCombined()
		if len(combined) > 0 && m.focusedInputIdx < len(combined) {
			cur := combined[m.focusedInputIdx]
			if !cur.IsArg {
				for _, f := range m.currentFlags() {
					if f.Name == cur.Name && f.InputType == "SORT_KEY" {
						entries = append(entries, entry{";", "picker"})
						break
					}
				}
			}
		}
	}

	// Contextual hints follow the base list after a separator, in the stable
	// order: i inputs, r recall, spc toggle.
	// "i" is a global key (see Update) — advertise it from every pane it works
	// from. getActiveCombined covers positional args as well as command-flag
	// and global-flag inputs, so a command whose only input is an arg still
	// gets the hint.
	if m.focusPane != focusInputs && !m.outputEnlarged && !m.docsEnlarged && len(m.getActiveCombined()) > 0 {
		contextual = append(contextual, entry{"i", "inputs"})
	}
	// "r" recalls from every navigation pane, enlarged views included — only
	// the inputs box, where it's a literal character, is excluded (see Update).
	if m.lastCmd != nil && m.focusPane != focusInputs {
		contextual = append(contextual, entry{"r", "recall"})
	}
	if m.focusPane == focusFlags {
		contextual = append(contextual, entry{"spc", "toggle"})
	}

	render := func(e entry) string {
		return helpKeyStyle.Render(e.key) + " " + helpDescStyle.Render(e.desc)
	}
	var parts []string
	for _, e := range entries {
		parts = append(parts, render(e))
	}
	leftBar := strings.Join(parts, " ")
	if len(contextual) > 0 {
		var ctx []string
		for _, e := range contextual {
			ctx = append(ctx, render(e))
		}
		leftBar += helpDescStyle.Render(" | ") + strings.Join(ctx, " ")
	}
	feedback := ""
	if m.copyErrorFlash {
		feedback = " " + copyErrorFlashStyle.Render("✗ copy failed")
	} else if m.copyFlash {
		feedback = " " + copyFlashStyle.Render("✓ copied")
	}

	mark := m.renderVersionBadge()
	if width < 3 {
		return ansi.Truncate(mark, max(0, width), "")
	}
	const padding = 2 // helpBarStyle adds one cell at each edge.
	const minGap = 1
	right := mark
	contentSpace := width - padding - minGap
	markWidth := lipgloss.Width(mark)
	hintSpace := contentSpace - markWidth
	name := displayFolderName(m.cwd)
	const folderPrefix, folderGap = "📂 ", "  "
	leftWidth := lipgloss.Width(leftBar + feedback)
	rightSpace := contentSpace - leftWidth
	folderSpace := rightSpace - lipgloss.Width(folderPrefix+folderGap) - markWidth
	if folder := shortenFolderName(name, folderSpace); folder != "" {
		// A leading combining character can change the width of the prefix.
		withFolder := cwdStyle.Render(folderPrefix+folder) + folderGap + mark
		if lipgloss.Width(withFolder) <= rightSpace {
			right = withFolder
		}
	}
	if leftWidth > hintSpace {
		if lipgloss.Width(feedback) > hintSpace {
			feedback = ansi.Truncate(feedback, hintSpace, "…")
		}
		leftBar = ansi.Truncate(leftBar, hintSpace-lipgloss.Width(feedback), "…")
	}
	left := leftBar + feedback
	gap := max(0, width-padding-lipgloss.Width(left)-lipgloss.Width(right))
	return helpBarStyle.Render(left + strings.Repeat(" ", gap) + right)
}

// Folder names can contain line breaks and other terminal controls on Unix.
func displayFolderName(name string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return ' '
		}
		return r
	}, name)
}

// blankColumn returns a height-tall, 1-column string of spaces, used to
// reserve width without rendering visible content (scrollbar gap, or the
// scrollbar itself when there's nothing to scroll).
func blankColumn(height int) string {
	if height < 1 {
		return ""
	}
	return strings.Repeat(" \n", height-1) + " "
}

// renderScrollbar draws a height-tall, 1-column vertical scroll indicator: a
// thumb (in the given style — scrollbarThumbStyle normally, an accent color
// to signal focus) over a dim track, sized to visible/total and positioned
// to yOffset/(total-visible). Returns a blank column when everything already
// fits (total <= visible), so it disappears rather than clutter the pane.
func renderScrollbar(height, total, visible, yOffset int, thumb lipgloss.Style) string {
	if height < 1 {
		return ""
	}
	if total <= visible {
		return blankColumn(height)
	}

	thumbSize := min(height, max(1, height*visible/total))
	thumbStart := 0
	if maxOffset := total - visible; maxOffset > 0 {
		thumbStart = yOffset * (height - thumbSize) / maxOffset
	}

	lines := make([]string, height)
	for i := range lines {
		if i >= thumbStart && i < thumbStart+thumbSize {
			lines[i] = thumb.Render("█")
		} else {
			lines[i] = scrollbarTrackStyle.Render("│")
		}
	}
	return strings.Join(lines, "\n")
}

// renderHorizontalScrollbar is renderScrollbar's transposed counterpart. It
// appears only when the content is wider than its visible area.
func renderHorizontalScrollbar(width, total, visible, xOffset int, thumb lipgloss.Style) string {
	if width < 1 {
		return ""
	}
	if total <= visible {
		return strings.Repeat(" ", width)
	}

	thumbSize := min(width, max(1, width*visible/total))
	thumbStart := 0
	if maxOffset := total - visible; maxOffset > 0 {
		thumbStart = xOffset * (width - thumbSize) / maxOffset
	}

	var b strings.Builder
	for i := range width {
		if i >= thumbStart && i < thumbStart+thumbSize {
			b.WriteString(thumb.Render("▬"))
		} else {
			b.WriteString(scrollbarTrackStyle.Render("─"))
		}
	}
	return b.String()
}

func truncateItem(s string, maxWidth int) string {
	// maxWidth accounts for border(2) + padding(2)
	available := maxWidth - 4
	if available < 3 {
		return s
	}
	runes := []rune(s)
	if len(runes) > available {
		return string(runes[:available-1]) + "…"
	}
	return s
}

// inputPromptWidth returns the width of the rendered "%15s : " label prefix
// used in renderInputPanes, so layoutViewports can size the textinput to
// exactly fill the remaining box width without duplicating the format string.
func inputPromptWidth(label string) int {
	return len(fmt.Sprintf("%15s : ", label))
}

func (m mainModel) renderInputPanes(width, height int, combined []InputItem) string {
	var b strings.Builder
	for i, item := range combined {
		if i > 0 {
			b.WriteString("\n")
		}

		prompt := fmt.Sprintf("%15s : ", item.Label)
		if m.focusPane == focusInputs && m.focusedInputIdx == i {
			prompt = selectedItemStyle.Render(prompt)
		} else {
			prompt = normalItemStyle.Render(prompt)
		}

		b.WriteString(prompt)
		b.WriteString(m.getInput(item).View())
	}

	invalid := m.validationFlash && (m.hasEmptyRequiredFlagInput() || m.hasEmptyRequiredGlobalInput() || m.hasEmptyRequiredArg())
	border, style := barFrameStyle(m.focusPane == focusInputs, false, invalid)
	lines := strings.Split(b.String(), "\n")
	for i := range lines {
		lines[i] = " " + lines[i]
	}
	return renderTitledBar("INPUTS", width, height, lines, border, style)
}

// Fixed dimensions for the global-options modal: a checklist column sized to
// its longest entry ("[x] --no-integrate-operation" = 28) beside a docs
// viewport. Long descriptions scroll inside the viewport, so the modal's
// footprint never changes with the highlighted flag.
const (
	globalListW = 30
	globalDocsW = 56
	globalDocsH = 18
)

func (m mainModel) aboutJutsuStatus() string {
	switch m.releaseStatus {
	case releaseCurrent:
		return versionGreenStyle.Render("✓")
	case releaseNewer:
		return aboutUpdateAvailableStyle.Render("update available")
	case releaseFailed:
		return helpDescStyle.Render("could not check for updates")
	case releaseSourceBuild:
		return helpDescStyle.Render("source build, not checked")
	default:
		return helpDescStyle.Render("checking for updates…")
	}
}

func (m mainModel) aboutJJVersionStatus() (version, status string) {
	supported := "v" + compatJJVersion
	version, _, _ = strings.Cut(m.jjVersion, "-")
	version = "v" + strings.TrimPrefix(strings.TrimPrefix(version, "jj "), "v")
	switch classifyJJVersion(m.jjVersion) {
	case jjWorks:
		return version, versionGreenStyle.Render("✓")
	case jjOlder:
		return version, versionRedStyle.Render("▲ older than the supported " + supported)
	case jjNewer:
		return version, versionRedStyle.Render("▲ newer than the supported " + supported)
	default:
		return "", helpDescStyle.Render("version not found (supported: " + supported + ")")
	}
}

func aboutFolderPath(path, home string) string {
	if home != "" && filepath.IsAbs(path) && filepath.IsAbs(home) {
		home = filepath.Clean(home)
		if filepath.Dir(home) != home {
			rel, err := filepath.Rel(home, path)
			sep := string(filepath.Separator)
			switch {
			case err == nil && rel == ".":
				path = "~"
			case err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+sep):
				path = "~" + sep + rel
			}
		}
	}
	return displayFolderName(path)
}

func shortenAboutPath(path string, cells int) string {
	if lipgloss.Width(path) <= cells {
		return path
	}
	if cells < 1 {
		return ""
	}

	sep := string(filepath.Separator)
	rest := path
	for {
		_, tail, found := strings.Cut(rest, sep)
		if !found || tail == "" {
			break
		}
		rest = tail
		if candidate := "…" + sep + rest; lipgloss.Width(candidate) <= cells {
			return candidate
		}
	}

	// TruncateLeft can keep a wide grapheme that straddles the cut.
	width := lipgloss.Width(rest)
	for skip := max(0, width-cells+1); skip < width; skip++ {
		if candidate := "…" + ansi.TruncateLeft(rest, skip, ""); lipgloss.Width(candidate) <= cells {
			return candidate
		}
	}
	return "…"
}

// renderAboutModal shows the folder, version details and update controls.
func (m mainModel) renderAboutModal() string {
	const docsURL = "https://aliq80.github.io/jutsu/"
	labelWidth := 10
	available := max(1, m.width-modalBoxStyle.GetHorizontalFrameSize())
	runningVersion, runningStatus := m.displayVersion(), m.aboutJutsuStatus()
	jjVersion, jjStatus := m.aboutJJVersionStatus()
	const statusGap = 2
	if m.width > 0 && m.width < 80 {
		// Reclaim label padding first, keeping one column after "folder".
		valueWidth := max(lipgloss.Width(docsURL),
			lipgloss.Width(runningVersion)+statusGap+lipgloss.Width(runningStatus),
			lipgloss.Width(jjVersion)+statusGap+lipgloss.Width(jjStatus))
		labelWidth = max(len("folder")+1, min(labelWidth, available-valueWidth))
	}
	home, _ := os.UserHomeDir()
	path := aboutFolderPath(m.cwdPath, home)
	if m.width > 0 {
		path = shortenAboutPath(path, available-labelWidth)
	}
	versionWidth := max(lipgloss.Width(runningVersion), lipgloss.Width(jjVersion))
	withStatus := func(version, status string) string {
		if version == "" {
			return status
		}
		gap := versionWidth - lipgloss.Width(version) + statusGap
		if m.width > 0 && labelWidth+versionWidth+statusGap+lipgloss.Width(status) > available {
			gap = statusGap
		}
		return version + strings.Repeat(" ", gap) + status
	}
	row := func(label, value string) string {
		return aboutLabelStyle.Render(label) + strings.Repeat(" ", labelWidth-len(label)) + value
	}
	lines := []string{
		"", // Replaced by the centered title after measuring the rows.
		"",
		row("folder", path),
		"",
		row("jutsu", withStatus(runningVersion, runningStatus)),
		row("jj", withStatus(jjVersion, jjStatus)),
		"",
		row("docs", docsURL),
	}
	// Show release details only when the startup check found a newer release.
	if m.latestReleaseVersion != "" {
		lines = append(lines,
			"",
			headerStyle.Render("Update available: ")+versionGreenStyle.Render(m.latestReleaseVersion),
			m.latestReleaseURL,
		)
	}
	if m.latestReleaseVersion != "" {
		lines = append(lines, "", updateActionStyle.Render("u  Update and restart"))
		if m.updater != nil {
			lines[len(lines)-1] = updateStatusStyle.Render("Updating…")
		}
		if m.updateStatus != "" {
			lines = append(lines, updateStatusStyle.Render(m.updateStatus))
		}
		if m.updateDownload != nil {
			width := 32
			if m.width > 0 {
				width = min(width, max(1, m.width-modalBoxStyle.GetHorizontalFrameSize()-7))
			}
			bar, counts := m.updateDownload.render(width)
			lines = append(lines, bar, updateStatusStyle.Render(counts))
		}
		if m.updateCommitting {
			lines = append(lines, updateStatusStyle.Render("Cannot cancel"))
		}
		if m.updater != nil && !m.updateCommitting {
			lines = append(lines, updateStatusStyle.Render("esc cancel and close · q cancel and quit"))
		}
	}
	// Short terminals can lose decorative blank lines without hiding controls.
	if m.height > 0 && len(lines)+modalBoxStyle.GetVerticalFrameSize() > m.height {
		compact := []string{lines[0]}
		for _, line := range lines[1:] {
			if line != "" {
				compact = append(compact, line)
			}
		}
		lines = compact
	}
	// Bound each line before Render: lipgloss Width wraps rather than clips.
	if m.width > 0 {
		for i, line := range lines {
			lines[i] = ansi.Truncate(line, available, "…")
		}
	}
	innerW := 0
	for _, line := range lines {
		if w := lipgloss.Width(line); w > innerW {
			innerW = w
		}
	}
	lines[0] = lipgloss.PlaceHorizontal(innerW, lipgloss.Center, headerStyle.Render("Jutsu"))
	return modalBoxStyle.Render(lipgloss.JoinVertical(lipgloss.Left, lines...))
}

var numericAboutVersion = regexp.MustCompile(`^[0-9]+\.[0-9]+\.[0-9]+([-+].+)?$`)

// displayVersion formats the release stamp or the latest jj tag for About.
func (m mainModel) displayVersion() string {
	version := jutsuVersion
	if version == "dev" && m.latestTag != "" {
		version = m.latestTag
	}
	if number := strings.TrimLeft(version, "v"); numericAboutVersion.MatchString(number) {
		return "v" + number
	}
	return version
}

// renderHostKeyModal renders the SSH host-key approval popup: the unknown host,
// the fingerprint(s) to verify, and the trust/cancel choices.
func (m mainModel) renderHostKeyModal() string {
	p := m.hostKeyPrompt
	lines := []string{
		headerStyle.Render("🔒  Unknown SSH host"),
		"",
		"Jutsu doesn't recognize " + hostAccentStyle.Render(p.host) + " yet.",
		"Verify this fingerprint, then trust it to continue:",
		"",
	}
	for fp := range strings.SplitSeq(strings.TrimRight(p.fingerprint, "\n"), "\n") {
		lines = append(lines, fingerprintStyle.Render("  "+fp))
	}
	hint := helpKeyStyle.Render("y") + " " + helpDescStyle.Render("trust") +
		"    " + helpKeyStyle.Render("n") + " " + helpDescStyle.Render("cancel")
	lines = append(lines, "", hint)
	return modalBoxStyle.Render(lipgloss.JoinVertical(lipgloss.Left, lines...))
}

// renderAuthModal renders the "remote needs input" popup used for credential
// prompts (or when the host key couldn't be scanned): a guided handoff to the
// real terminal, or cancel.
func (m mainModel) renderAuthModal() string {
	// The hint says only "continue" — where it continues is already in the
	// question above it.
	question := "Jutsu can't collect here. Continue in the terminal?"
	if currentMux() != nil {
		question = "Jutsu can't collect here. Continue in a split pane?"
	}
	hint := helpKeyStyle.Render("enter") + " " + helpDescStyle.Render("continue") +
		"    " + helpKeyStyle.Render("esc") + " " + helpDescStyle.Render("cancel")
	lines := []string{
		headerStyle.Render("🔑  Remote needs input"),
		"",
		"This remote needs a sign-in or key passphrase that",
		question,
		"",
		hint,
	}
	return modalBoxStyle.Render(lipgloss.JoinVertical(lipgloss.Left, lines...))
}

// renderGlobalFlagsModal renders the "g"-triggered popup listing jj's global
// options (m.globalFlags): checklist on the left, the highlighted flag's
// full docs in a scrollable viewport on the right. Values for flags that
// need one are edited in the regular input bar after closing, not here.
func (m mainModel) renderGlobalFlagsModal() string {
	var list strings.Builder
	for i, f := range m.globalFlags {
		if i > 0 {
			list.WriteString("\n")
		}
		check := "[ ]"
		if f.Selected {
			check = "[x]"
		} else if isConflicted(f, m.globalFlags) {
			check = "[-]"
		}
		label := fmt.Sprintf("%s %s", check, flagBarForm(f))
		switch {
		case i == m.globalFlagIdx:
			list.WriteString(selectedItemStyle.Render(label))
		case f.Selected:
			list.WriteString(activeSelectionStyle.Render(label))
		case isConflicted(f, m.globalFlags):
			list.WriteString(flagConflictedStyle.Render(label))
		default:
			list.WriteString(flagUnselectedStyle.Render(label))
		}
	}

	// Shrink the docs window on very short terminals (modal chrome around
	// the columns is 6 rows); width — and thus the wrapped content — never
	// changes, and the checklist's 11 rows are the floor.
	docsH := globalDocsH
	if avail := m.height - 6; avail < docsH {
		docsH = max(len(m.globalFlags), avail)
	}
	docs := m.globalDocs
	docs.SetHeight(docsH)
	// A peach scrollbar thumb signals the docs column has ↑↓ focus.
	thumb := scrollbarThumbStyle
	if m.globalModalDocsFocus {
		thumb = lipgloss.NewStyle().Foreground(colorPeach)
	}
	scrollbar := renderScrollbar(docsH, docs.TotalLineCount(), docs.VisibleLineCount(), docs.YOffset(), thumb)
	docsContent := lipgloss.JoinHorizontal(lipgloss.Top, docs.View(), blankColumn(docsH), scrollbar)

	// Each column is a title-boxed pane in the main composer's focus
	// language: the column ↑↓ currently drives gets the thick peach border.
	listT, listC := activeTitleBorderStyle, activeContentBorderStyle
	docsT, docsC := inactiveTitleBorderStyle, inactiveContentBorderStyle
	if m.globalModalDocsFocus {
		listT, listC = inactiveTitleBorderStyle, inactiveContentBorderStyle
		docsT, docsC = activeTitleBorderStyle, activeContentBorderStyle
	}

	// Pad the checklist to the docs height so both panes line up.
	listLines := strings.Split(list.String(), "\n")
	for len(listLines) < docsH {
		listLines = append(listLines, "")
	}

	const listPaneW = globalListW + 4 // content + border(2)/padding(2), like the composer panes
	const docsPaneW = globalDocsW + scrollbarW + scrollbarGapW + 4

	listPane := lipgloss.JoinVertical(lipgloss.Left,
		listT.Width(listPaneW).Align(lipgloss.Center).Render(headerStyle.Render("GLOBAL OPTIONS")),
		listC.Width(listPaneW).Height(docsH+1).Render(strings.Join(listLines, "\n")),
	)
	docsPane := lipgloss.JoinVertical(lipgloss.Left,
		docsT.Width(docsPaneW).Align(lipgloss.Center).Render(headerStyle.Render("DOCS")),
		docsC.Width(docsPaneW).Height(docsH+1).Render(docsContent),
	)

	hint := func(key, desc string) string {
		return helpKeyStyle.Render(key) + " " + helpDescStyle.Render(desc)
	}
	var footer string
	if m.globalModalDocsFocus {
		footer = hint("↑↓", "scroll") + "  " + hint("←", "options") + "  " + hint("esc", "close") + "  " + hint("q", "quit")
	} else {
		footer = hint("↑↓", "navigate") + "  " + hint("→", "docs") + "  " + hint("spc", "toggle") + "  " + hint("esc", "close") + "  " + hint("q", "quit")
	}
	footer = lipgloss.PlaceHorizontal(listPaneW+docsPaneW, lipgloss.Center, footer)

	content := lipgloss.JoinVertical(lipgloss.Left,
		lipgloss.JoinHorizontal(lipgloss.Top, listPane, docsPane),
		"",
		footer,
	)
	return modalFrameStyle.Render(content)
}

// renderSortKeyPickerModal renders the picker modal for SORT_KEY inputs.
func (m mainModel) renderSortKeyPickerModal() string {
	maxRows := max(1, m.height-10)
	start := 0
	if m.pickerFocusedIdx >= maxRows {
		start = m.pickerFocusedIdx - maxRows + 1
	}
	end := min(len(m.pickerAllEntries), start+maxRows)
	var b strings.Builder
	for i, e := range m.pickerAllEntries[start:end] {
		row := start + i
		if i > 0 {
			b.WriteString("\n")
		}
		// Determine if selected and compute rank/arrow.
		dir := m.pickerSelection[e.Canonical]
		var line string
		if dir != DirUnselected {
			// Find rank in selection order.
			rank := 0
			for idx, canon := range m.pickerOrder {
				if canon == e.Canonical {
					rank = idx + 1
					break
				}
			}
			arrow := ""
			if dir == DirAscending {
				arrow = "↑"
			} else if dir == DirDescending {
				arrow = "↓"
			}
			line = fmt.Sprintf("[%d%s] %s", rank, arrow, e.Label)
		} else {
			line = e.Label
		}
		if row == m.pickerFocusedIdx {
			b.WriteString(selectedItemStyle.Render(line))
		} else {
			b.WriteString(normalItemStyle.Render(line))
		}
	}
	// Footer hints for picker actions.
	hint := func(key, desc string) string {
		return helpKeyStyle.Render(key) + " " + helpDescStyle.Render(desc)
	}
	footer := hint("space", "toggle") + "  " + hint("enter", "apply") + "  " + hint("esc", "cancel")
	content := lipgloss.JoinVertical(lipgloss.Left, b.String(), "", footer)
	return modalBoxStyle.Render(content)
}
