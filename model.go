package main

import (
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"time"

	"charm.land/bubbles/v2/spinner"
	"charm.land/bubbles/v2/textinput"
	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

type clearValidationFlashMsg struct{}
type clearCopyFlashMsg struct{}

type mainModel struct {
	updater          *updateAttempt
	updateStatus     string
	updateDownload   *updateDownloadProgress
	updateCommitting bool
	updateRestart    *updateTransaction
	// Picker state for SORT_KEY inputs
	sortKeyPickerOpen bool
	pickerProvider    *ChoiceProvider
	pickerAllEntries  []*ChoiceEntry
	pickerSelection   map[string]Direction
	pickerOrder       []string
	pickerFocusedIdx  int
	pickerInputName   string

	categories    []Category
	focusPane     int
	lastFocusPane int
	catIdx        int
	cmdIdx        int
	subIdx        int
	flagIdx       int
	catScroll     int
	cmdScroll     int
	subScroll     int
	flagScroll    int
	paneH         int // composer pane height; content = paneH - 4
	maxInputsHt   int // fixed reservation for the inputs box; see maxInputsHeight()

	globalFlags          []Flag // jj's global options — selected independent of catIdx/cmdIdx/subIdx
	globalFlagIdx        int
	globalFlagsModalOpen bool
	globalModalDocsFocus bool           // true → ↑↓ scroll the docs column instead of the checklist
	globalDocs           viewport.Model // docs column inside the global-options modal

	output          viewport.Model
	outputLines     []string
	outputEnlarged  bool
	docs            viewport.Model
	docsEnlarged    bool
	inputs          map[string]textinput.Model // keyed by flag Name
	argInputs       map[string]textinput.Model // keyed by Arg Name
	focusedInputIdx int

	inv     jjInvocation // the composed command: literal argv + its display forms
	running bool
	spinner spinner.Model    // animates only while running (see spinner.TickMsg)
	lastCmd *commandSnapshot // nil until first command executes

	// Remote-prompt modals (see execResultMsg classification). A failed
	// push/fetch/clone that needed a prompt surfaces one of these instead of
	// a raw error.
	hostKeyModalOpen bool              // SSH host-key approval popup
	hostKeyPrompt    hostKeyFetchedMsg // host / fingerprint / keyscan lines / invocation to retry
	hostKeyTried     bool              // loop guard: only offer the host-key modal once per run
	authModalOpen    bool              // "continue in terminal" popup for credential prompts
	authModalInv     jjInvocation      // the command that popup would retry via the pty handoff
	aboutModalOpen   bool              // About popup with version, release link, and updater (opened via ?)

	validationFlash bool
	copyFlash       bool
	copyErrorFlash  bool // set on a failed clipboard copy; suppresses the green success indicator
	jjVersion       string
	latestTag       string // latest jj tag resolved at startup; overrides "dev" in the about modal
	releaseStatus   releaseCheckStatus
	// latestReleaseVersion / latestReleaseURL hold a newer Jutsu GitHub release
	// detected at startup (non-empty only when one was found). They drive the
	// persistent update status row and the About-modal update details.
	latestReleaseVersion string
	latestReleaseURL     string
	cwd                  string
	cwdPath              string

	width  int
	height int

	// backdrop is a snapshot of the model taken the instant before a modal
	// opens (global-options / host-key / auth). View() reflows it at the
	// current width/height and overlays the modal on top, so the full app
	// frame stays visible — frozen at its pre-modal state — behind the
	// popup. nil outside of a modal.
	backdrop *mainModel
}

// freezeBackdrop snapshots the current visual state for the modal backdrop.
// Call this before flipping a *ModalOpen flag, not after, so the snapshot
// shows the screen as it looked right before the modal took over.
//
// A plain `snap := *m` copy would share the reference-type fields
// (categories, globalFlags, inputs, argInputs, outputLines) with the live
// model: Flag.Selected is mutated through those backing arrays (toggleFlagAt,
// restoreLastCmd) and inputs/argInputs entries are reassigned (setInput), so
// the "frozen" backdrop could be silently rewritten. Each field is therefore
// deep-copied below.
func (m *mainModel) freezeBackdrop() {
	snap := *m
	snap.backdrop = nil // a frozen backdrop never carries its own backdrop

	snap.categories = cloneCategories(m.categories)
	snap.globalFlags = cloneFlags(m.globalFlags)
	snap.inputs = cloneTextInputs(m.inputs)
	snap.argInputs = cloneTextInputs(m.argInputs)

	// outputLines is always reassigned wholesale rather than mutated in
	// place, so sharing its backing array would be safe today — but a
	// fresh copy costs nothing and removes the assumption entirely.
	snap.outputLines = append([]string(nil), m.outputLines...)

	m.backdrop = &snap
}

// cloneFlags deep-copies a []Flag so mutations to Selected (or anything
// else) on the original slice can never be observed through the copy.
// ConflictingFlags is left sharing its backing array since it's populated
// once at load time and never mutated.
func cloneFlags(fs []Flag) []Flag {
	if fs == nil {
		return nil
	}
	out := make([]Flag, len(fs))
	copy(out, fs)
	return out
}

// cloneArgs deep-copies a []Arg. Arg has no mutable fields, but a fresh
// slice keeps the contract simple: nothing in a frozen snapshot shares a
// backing array with the live model.
func cloneArgs(as []Arg) []Arg {
	if as == nil {
		return nil
	}
	out := make([]Arg, len(as))
	copy(out, as)
	return out
}

// cloneSubCommands deep-copies a []SubCommand, including each entry's Args
// and Flags slices.
func cloneSubCommands(scs []SubCommand) []SubCommand {
	if scs == nil {
		return nil
	}
	out := make([]SubCommand, len(scs))
	for i, sc := range scs {
		sc.Args = cloneArgs(sc.Args)
		sc.Flags = cloneFlags(sc.Flags)
		out[i] = sc
	}
	return out
}

// cloneCommands deep-copies a []Command, including each entry's Args,
// SubCmds, and Flags slices.
func cloneCommands(cmds []Command) []Command {
	if cmds == nil {
		return nil
	}
	out := make([]Command, len(cmds))
	for i, cmd := range cmds {
		cmd.Args = cloneArgs(cmd.Args)
		cmd.SubCmds = cloneSubCommands(cmd.SubCmds)
		cmd.Flags = cloneFlags(cmd.Flags)
		out[i] = cmd
	}
	return out
}

// cloneCategories deep-copies the entire category tree. Selected is toggled
// in place on Flag entries nested arbitrarily deep inside it (Category ->
// Command -> Flags, or Category -> Command -> SubCommand -> Flags), so
// every level needs its own fresh slice.
func cloneCategories(cats []Category) []Category {
	if cats == nil {
		return nil
	}
	out := make([]Category, len(cats))
	for i, c := range cats {
		c.Commands = cloneCommands(c.Commands)
		out[i] = c
	}
	return out
}

// cloneTextInput returns an independent copy of a textinput.Model. Textinput
// keeps its text in an unexported []rune buffer that some of its own mutating
// methods (e.g. insertRunesFromUserInput's `head = append(head, r)`) can grow
// in place, which — if the buffer's backing array were shared with a frozen
// backdrop copy — could silently overwrite runes visible through the frozen
// copy. Rebuilding via the public API avoids sharing that buffer at all.
func cloneTextInput(t textinput.Model) textinput.Model {
	clone := textinput.New()
	clone.Prompt = t.Prompt
	clone.Placeholder = t.Placeholder
	clone.EchoMode = t.EchoMode
	clone.EchoCharacter = t.EchoCharacter
	clone.CharLimit = t.CharLimit
	clone.KeyMap = t.KeyMap
	clone.SetVirtualCursor(t.VirtualCursor())
	clone.SetStyles(t.Styles())
	clone.SetWidth(t.Width())
	clone.SetValue(t.Value())
	clone.SetCursor(t.Position())
	if t.Focused() {
		clone.Focus()
	} else {
		clone.Blur()
	}
	return clone
}

// cloneTextInputs deep-copies a map of textinput.Model, both so the map
// itself is a distinct object (setInput reassigns entries in place on the
// live map) and so no entry's rune buffer is shared with the live model.
func cloneTextInputs(in map[string]textinput.Model) map[string]textinput.Model {
	if in == nil {
		return nil
	}
	out := make(map[string]textinput.Model, len(in))
	for k, v := range in {
		out[k] = cloneTextInput(v)
	}
	return out
}

type InputItem struct {
	Name  string
	Label string
	IsArg bool
}

func (m mainModel) getInput(item InputItem) textinput.Model {
	if item.IsArg {
		return m.argInputs[item.Name]
	}
	return m.inputs[item.Name]
}

func (m mainModel) setInput(item InputItem, ti textinput.Model) {
	if item.IsArg {
		m.argInputs[item.Name] = ti
	} else {
		m.inputs[item.Name] = ti
	}
}

type commandSnapshot struct {
	catIdx        int
	cmdIdx        int
	subIdx        int
	flagIdx       int
	composerPane  int               // focusPane at capture time (lastFocusPane, a composer pane 0–3)
	selectedFlags map[string]bool   // flag Name → Selected
	inputValues   map[string]string // flag Name → text input value
	argValues     map[string]string // arg Name → text input value
}

func newModel() mainModel {
	cats := loadCategories()
	vp := viewport.New()
	vp.SetWidth(80)
	vp.SetHeight(20)
	vp.Style = outputStyle

	dv := viewport.New()
	dv.SetWidth(80)
	dv.SetHeight(10)

	// The global-options modal is fixed-size, so its docs viewport is sized
	// once here; wordWrap in refreshGlobalDocs relies on this width.
	gv := viewport.New()
	gv.SetWidth(globalDocsW)
	gv.SetHeight(globalDocsH)

	cwd, cwdPath := "?", "?"
	if wd, err := os.Getwd(); err == nil {
		cwd, cwdPath = filepath.Base(wd), wd
	}

	m := mainModel{
		categories:  cats,
		focusPane:   focusCategories,
		output:      vp,
		docs:        dv,
		globalDocs:  gv,
		inputs:      make(map[string]textinput.Model),
		argInputs:   make(map[string]textinput.Model),
		cwd:         cwd,
		cwdPath:     cwdPath,
		maxInputsHt: maxInputsHeight(cats),
		globalFlags: loadGlobalFlags(),
		spinner:     spinner.New(spinner.WithSpinner(spinner.Dot), spinner.WithStyle(runningStyle)),
	}

	// Pre-initialize textinputs for mandatory flags so the input pane renders
	// correctly the moment the user lands on a command that has them.
	for ci := range cats {
		for cmi := range cats[ci].Commands {
			initMandatoryFlagInputs(cats[ci].Commands[cmi].Flags, m.inputs)
			for si := range cats[ci].Commands[cmi].SubCmds {
				initMandatoryFlagInputs(cats[ci].Commands[cmi].SubCmds[si].Flags, m.inputs)
			}
		}
	}
	initMandatoryFlagInputs(m.globalFlags, m.inputs)

	m.inv = m.buildInvocation()
	m.refreshDocs()
	return m
}

func (m mainModel) Init() tea.Cmd {
	return tea.Batch(fetchJJVersion(), fetchLatestTag(), checkRelease())
}

func (m mainModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case updateEvent:
		return m.handleUpdateEvent(msg)
	case updateHandoffMsg:
		return m.handleUpdateHandoff(msg)
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.layoutViewports()
		return m, nil

	case execResultMsg:
		if msg.err != nil && needsNavigationPrompt(msg.inv, msg.output) {
			m.running = true
			return m, tea.Batch(m.spinner.Tick, executeHandoff(msg.inv, true))
		}
		m.running = false

		// A failed remote op may have hit a prompt the detached (no-tty) run
		// couldn't answer. Classify and surface the right modal instead of a
		// raw error line. See the classifiers in commands_exec.go.
		if msg.err != nil && isRemoteGitCommand(msg.inv) {
			switch {
			case isUnknownHostKey(msg.output) && !m.hostKeyTried:
				// First connect to an unknown host: scan its key off the
				// Update loop, then show the fingerprint-approval modal.
				m.hostKeyTried = true
				m.running = true
				return m, tea.Batch(m.spinner.Tick, fetchHostKey(msg.inv))
			case isAuthFailure(msg.output):
				// Credentials needed: offer the guided terminal handoff.
				m.freezeBackdrop()
				m.authModalOpen = true
				m.authModalInv = msg.inv
				return m, nil
			}
		}

		lines := commandEchoLines(msg.inv.short)
		if msg.err != nil {
			errorMsg := msg.err.Error()
			if msg.output != "" {
				errorMsg = msg.output + "\n" + errorMsg
			}
			lines = append(lines, strings.Split(strings.TrimRight(errorMsg, "\n"), "\n")...)
		} else if strings.TrimSpace(msg.output) != "" {
			lines = append(lines, strings.Split(strings.TrimRight(msg.output, "\n"), "\n")...)
		} else {
			lines = append(lines, "✓ Command completed successfully (no output)")
		}

		m.setOutputLines(lines)
		m.resetCurrentFlags()
		return m, nil

	case hostKeyFetchedMsg:
		m.running = false
		if msg.err != nil {
			// Couldn't scan/resolve the host key — fall back to the guided
			// terminal handoff so real ssh can prompt.
			m.freezeBackdrop()
			m.authModalOpen = true
			m.authModalInv = msg.push
			return m, nil
		}
		m.hostKeyPrompt = msg
		m.freezeBackdrop()
		m.hostKeyModalOpen = true
		return m, nil

	case knownHostAddedMsg:
		if msg.err != nil {
			m.running = false
			lines := commandEchoLines(msg.push.short)
			lines = append(lines, errorStyle.Render("✗ could not update known_hosts: "+msg.err.Error()))
			m.setOutputLines(lines)
			return m, nil
		}
		// Host now trusted — silently retry the original push, same literal args.
		m.running = true
		return m, tea.Batch(m.spinner.Tick, executeCommand(msg.push))

	case execFallbackMsg:
		// herdr couldn't give us a terminal — suspend the TUI and use the
		// ordinary pty handoff instead of failing the command outright.
		return m, executeInteractive(msg.inv, msg.plain)

	case execInteractiveResultMsg:
		// The subprocess ran on a pty; msg.output holds the plain-text tail
		// recovered after its alternate screen closed, if any was found.
		m.running = false
		lines := commandEchoLines(msg.inv.short)

		if msg.err != nil {
			errorMsg := msg.err.Error()
			if msg.output != "" {
				errorMsg = msg.output + "\n" + errorMsg
			}
			lines = append(lines, strings.Split(errorMsg, "\n")...)
		} else if msg.output != "" {
			lines = append(lines, strings.Split(msg.output, "\n")...)
		} else {
			lines = append(lines, "✓ Command completed (output shown in the terminal)")
		}

		m.setOutputLines(lines)
		m.resetCurrentFlags()
		return m, nil

	case jjVersionMsg:
		m.jjVersion = string(msg)
		return m, nil

	case latestTagMsg:
		m.latestTag = string(msg)
		return m, nil

	case releaseCheckMsg:
		m.releaseStatus = msg.status
		hadUpdate := m.latestReleaseVersion != ""
		m.latestReleaseVersion, m.latestReleaseURL = msg.version, msg.url
		if m.width > 0 && hadUpdate != (msg.version != "") {
			m.layoutViewports()
		}
		return m, nil

	case clearValidationFlashMsg:
		m.validationFlash = false
		return m, nil

	case copyDoneMsg:
		if msg.err != nil {
			m.copyFlash = false
			m.copyErrorFlash = true
		} else {
			m.copyFlash = true
			m.copyErrorFlash = false
		}
		return m, copyFlashTimer()

	case clearCopyFlashMsg:
		m.copyFlash = false
		m.copyErrorFlash = false
		return m, nil

	case tea.MouseWheelMsg:
		if m.globalFlagsModalOpen {
			return m.handleGlobalFlagsModalMouse(msg)
		}
		if m.sortKeyPickerOpen {
			// While picker modal is open, ignore wheel events to keep backdrop stable.
			return m, nil
		}
		if m.hostKeyModalOpen || m.authModalOpen || m.aboutModalOpen {
			return m, nil
		}
		if m.outputEnlargedActive() {
			height := m.height - 6
			if msg.Y < height {
				if msg.Button == tea.MouseWheelUp && m.output.YOffset() > 0 {
					m.output.SetYOffset(m.output.YOffset() - 1)
				} else if msg.Button == tea.MouseWheelDown {
					m.output.SetYOffset(m.output.YOffset() + 1)
				}
			}
			return m, nil
		}

		if m.docsEnlargedActive() {
			height := m.height - 6
			if msg.Y < height {
				if msg.Button == tea.MouseWheelUp && m.docs.YOffset() > 0 {
					m.docs.SetYOffset(m.docs.YOffset() - 1)
				} else if msg.Button == tea.MouseWheelDown {
					m.docs.SetYOffset(m.docs.YOffset() + 1)
				}
			}
			return m, nil
		}

		leftWidth, _ := m.getLayoutWidths()
		_, docsTop, bottom := m.paneRows()

		if msg.X >= leftWidth && msg.Y < bottom {
			if msg.Button == tea.MouseWheelUp && m.output.YOffset() > 0 {
				m.output.SetYOffset(m.output.YOffset() - 1)
			} else if msg.Button == tea.MouseWheelDown {
				m.output.SetYOffset(m.output.YOffset() + 1)
			}
		} else if msg.X < leftWidth && msg.Y >= docsTop && msg.Y < bottom {
			if msg.Button == tea.MouseWheelUp && m.docs.YOffset() > 0 {
				m.docs.SetYOffset(m.docs.YOffset() - 1)
			} else if msg.Button == tea.MouseWheelDown {
				m.docs.SetYOffset(m.docs.YOffset() + 1)
			}
		}
		return m, nil

	case tea.MouseClickMsg:
		if m.globalFlagsModalOpen {
			return m.handleGlobalFlagsModalClick(msg)
		}
		if m.sortKeyPickerOpen {
			return m, nil
		}
		if m.hostKeyModalOpen || m.authModalOpen || m.aboutModalOpen {
			return m, nil
		}
		if msg.Button != tea.MouseLeft {
			return m, nil
		}
		if m.outputEnlargedActive() {
			height := m.height - 6
			if msg.Y >= height && msg.Y < height+5 {
				m.outputEnlarged = false
				m.layoutViewports()
				if m.hasIncompleteInputs() {
					m.validationFlash = true
					return m, flashTimer()
				}
				m.focusPane = focusCmdBar
				m.inv = m.buildInvocation()
			}
			return m, nil
		}

		if m.docsEnlargedActive() {
			height := m.height - 6
			if msg.Y >= height && msg.Y < height+5 {
				m.docsEnlarged = false
				m.layoutViewports()
				m.refreshDocs()
				if m.hasIncompleteInputs() {
					m.validationFlash = true
					return m, flashTimer()
				}
				m.focusPane = focusCmdBar
				m.inv = m.buildInvocation()
			}
			return m, nil
		}

		leftWidth, _ := m.getLayoutWidths()
		composerH, docsTop, bottom := m.paneRows()

		switch {
		case msg.X >= leftWidth && msg.Y < bottom:
			if m.focusPane <= focusFlags {
				m.lastFocusPane = m.focusPane
			}
			m.focusPane = focusOutput
		case msg.X < leftWidth && msg.Y >= docsTop && msg.Y < bottom:
			if m.focusPane <= focusFlags {
				m.lastFocusPane = m.focusPane
			}
			m.focusPane = focusDocs
		case msg.X < leftWidth && msg.Y >= composerH && msg.Y < docsTop:
			// The box's top border owns the first row, so the Nth row
			// of the box is input N-1.
			return m, m.focusInput(msg.Y - composerH - 1)
		case msg.Y >= bottom && msg.Y < bottom+5:
			if m.hasIncompleteInputs() {
				m.validationFlash = true
				return m, flashTimer()
			}
			if m.focusPane <= focusFlags {
				m.lastFocusPane = m.focusPane
			}
			m.focusPane = focusCmdBar
			m.inv = m.buildInvocation()
		case msg.X < leftWidth && msg.Y < composerH:
			switch {
			case msg.X < catPaneW:
				m.focusPane = focusCategories
			case msg.X < catPaneW+cmdPaneW:
				m.focusPane = focusCommands
			case msg.X < catPaneW+cmdPaneW+subPaneW:
				if len(m.currentSubCommands()) > 0 {
					m.focusPane = focusSubcmds
				}
			default:
				if m.enterFlagsPane() {
					m.focusPane = focusFlags
				}
			}
		}
		return m, nil

	case spinner.TickMsg:
		// Ticks stop themselves once the command finishes — an idle Jutsu
		// shouldn't redraw every frame.
		if !m.running {
			return m, nil
		}
		var cmd tea.Cmd
		m.spinner, cmd = m.spinner.Update(msg)
		return m, cmd

	case tea.KeyPressMsg:
		if m.globalFlagsModalOpen {
			return m.handleGlobalFlagsModalKeys(msg)
		}
		if m.hostKeyModalOpen {
			return m.handleHostKeyModalKeys(msg)
		}
		if m.authModalOpen {
			return m.handleAuthModalKeys(msg)
		}
		if m.aboutModalOpen {
			return m.handleAboutModalKeys(msg)
		}
		if m.sortKeyPickerOpen {
			// Route picker keys directly, isolating modal handling before generic shortcuts.
			return m.handleInputKeys(msg)
		}
		switch msg.String() {
		case "ctrl+c":
			return m, tea.Quit
		case "q":
			if m.focusPane != focusInputs {
				return m, tea.Quit
			}
		case "g":
			if m.focusPane != focusInputs {
				m.freezeBackdrop()
				m.globalFlagsModalOpen = true
				m.globalModalDocsFocus = false // always open on the checklist
				m.refreshGlobalDocs()
				return m, nil
			}
		case "o":
			if m.outputEnlargedActive() {
				// Return from enlarged output to the normal output pane:
				// clear the enlarged flag but keep focus on output.
				m.outputEnlarged = false
				m.layoutViewports()
				return m, nil
			}
			if m.focusPane == focusOutput {
				return m.exitOutput()
			}
			if m.focusPane != focusInputs && !m.docsEnlarged {
				if m.focusPane <= focusFlags {
					m.lastFocusPane = m.focusPane
				}
				m.focusPane = focusOutput
				return m, nil
			}
		case "O":
			if m.outputEnlargedActive() {
				return m.exitOutput()
			}
			if m.focusPane != focusInputs && !m.docsEnlarged {
				if m.focusPane <= focusFlags {
					m.lastFocusPane = m.focusPane
				}
				m.focusPane = focusOutput
				m.outputEnlarged = true
				m.layoutViewports()
				return m, nil
			}
		case "d":
			if m.docsEnlargedActive() {
				// Return from enlarged docs to the normal docs pane: clear
				// the enlarged flag, keep focus on docs, and re-wrap docs at
				// the restored (normal) width.
				m.docsEnlarged = false
				m.layoutViewports()
				m.refreshDocs()
				return m, nil
			}
			if m.focusPane == focusDocs {
				return m.exitDocs()
			}
			if !m.outputEnlarged && m.focusPane != focusInputs {
				if m.focusPane <= focusFlags {
					m.lastFocusPane = m.focusPane
				}
				m.focusPane = focusDocs
				return m, nil
			}
		case "D":
			if m.docsEnlargedActive() {
				return m.exitDocs()
			}
			if m.focusPane != focusInputs && !m.outputEnlarged {
				if m.focusPane <= focusFlags {
					m.lastFocusPane = m.focusPane
				}
				content := m.docsContent() // capture against the pre-switch focus pane
				m.docsEnlarged = true
				m.focusPane = focusDocs
				m.layoutViewports() // now sees docsEnlargedActive() == true, sizes for enlarged width
				m.setDocsContent(content)
				return m, nil
			}
		case "i":
			// Jump into the inputs box from any pane — including Categories,
			// where the global-options modal can leave a pending global input.
			// Blocked inside the inputs box itself, where "i" is a character
			// to type, and in the enlarged views, which don't draw the box —
			// same guard as d/o. Enter stays reserved for execute.
			if m.focusPane != focusInputs && !m.outputEnlarged && !m.docsEnlarged {
				if cmd := m.focusInput(0); cmd != nil {
					return m, cmd
				}
			}
		case "r":
			// Recall the last executed command from any navigation pane —
			// composer, output, docs, command bar. Blocked in the inputs box,
			// where "r" is a character to type, and a no-op with nothing
			// recorded. Enlarged views are cleared first: the restore rebuilds
			// layout for the saved composer pane, which never renders enlarged.
			if m.focusPane != focusInputs && m.lastCmd != nil {
				m.outputEnlarged = false
				m.docsEnlarged = false
				m.restoreLastCmd()
				return m, nil
			}
		case "?":
			// Open the about modal (version + docs link). Blocked in the
			// inputs pane, where "?" is a literal character being typed.
			// Freeze the backdrop before marking the modal open — same
			// ordering as the other modal paths.
			if m.focusPane != focusInputs {
				m.freezeBackdrop()
				m.aboutModalOpen = true
				return m, nil
			}
		}

		switch m.focusPane {
		case focusCmdBar:
			return m.handleCmdBarKeys(msg)
		case focusOutput:
			return m.handleOutputKeys(msg)
		case focusInputs:
			return m.handleInputKeys(msg)
		case focusDocs:
			return m.handleDocsKeys(msg)
		default:
			return m.handleComposerKeys(msg)
		}

	default:
		// Route internal textinput messages (cursor blink, pasteMsg from Ctrl+V, etc.)
		// back to the focused input so the textinput can handle its own async commands.
		if m.focusPane == focusInputs {
			active := m.getActiveCombined()
			if len(active) > 0 {
				if m.focusedInputIdx >= len(active) {
					m.focusedInputIdx = len(active) - 1
				}
				item := active[m.focusedInputIdx]
				ti := m.getInput(item)
				var cmd tea.Cmd
				ti, cmd = ti.Update(msg)
				m.setInput(item, ti)
				m.inv = m.buildInvocation()
				return m, cmd
			}
		}
	}

	return m, nil
}

func (m mainModel) handleComposerKeys(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "tab":
		if m.hasIncompleteInputs() {
			m.validationFlash = true
			return m, flashTimer()
		}
		m.lastFocusPane = m.focusPane
		m.focusPane = focusCmdBar
		m.inv = m.buildInvocation()
		return m, nil

	case "right", "l":
		if m.focusPane < focusFlags {
			next := m.focusPane + 1
			if next == focusSubcmds && len(m.currentSubCommands()) == 0 {
				next++
			}
			if next == focusFlags && !m.enterFlagsPane() {
				next = m.focusPane
			}
			m.focusPane = next
			m.clampIndices()
		}
		m.inv = m.buildInvocation()
		m.layoutViewports()
		m.refreshDocs()
		return m, nil

	case "left", "h":
		if m.focusPane > focusCategories {
			m.focusPane--
			if m.focusPane == focusSubcmds && len(m.currentSubCommands()) == 0 {
				m.focusPane--
			}
			m.clampIndices()
		}
		m.inv = m.buildInvocation()
		m.layoutViewports()
		m.refreshDocs()
		return m, nil

	case "down", "j":
		m.navigateDown()
		m.clampFocusPane()
		m.inv = m.buildInvocation()
		m.layoutViewports()
		m.reclampAllScrolls()
		m.refreshDocs()
		return m, nil

	case "up", "k":
		m.navigateUp()
		m.clampFocusPane()
		m.inv = m.buildInvocation()
		m.layoutViewports()
		m.reclampAllScrolls()
		m.refreshDocs()
		return m, nil

	case "space":
		if m.focusPane == focusFlags {
			m.toggleFlag()
		}
		m.inv = m.buildInvocation()
		m.layoutViewports()
		m.reclampAllScrolls()
		m.refreshDocs()
		return m, nil
	}

	return m, nil
}

func (m mainModel) handleCmdBarKeys(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "enter":
		if m.inv.short != "" && !m.running {
			if m.hasIncompleteInputs() {
				m.validationFlash = true
				return m, flashTimer()
			}
			m.lastCmd = m.captureSnapshot()
			m.running = true
			m.hostKeyTried = false // a fresh run may legitimately hit the host-key modal again
			m.focusPane = m.lastFocusPane
			if m.isInteractiveInvocation() {
				return m, executeHandoff(m.inv, false)
			}
			return m, tea.Batch(m.spinner.Tick, executeCommand(m.inv))
		}
	case "c":
		return m, copyToClipboard(m.inv.long)
	case "esc":
		m.focusPane = m.lastFocusPane
		return m, nil
	case "q":
		return m, tea.Quit
	}
	return m, nil
}

func (m mainModel) handleOutputKeys(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "down", "j":
		m.output.SetYOffset(m.output.YOffset() + 1)
	case "up", "k":
		if m.output.YOffset() > 0 {
			m.output.SetYOffset(m.output.YOffset() - 1)
		}
	case "pgdown":
		m.output.SetYOffset(m.output.YOffset() + m.output.Height()/2)
	case "pgup":
		newOffset := max(0, m.output.YOffset()-m.output.Height()/2)
		m.output.SetYOffset(newOffset)
	case "right", "l":
		m.output.ScrollRight(4)
	case "left", "h":
		m.output.ScrollLeft(4)
	case "c":
		text := stripANSI(strings.Join(m.outputLines, "\n"))
		return m, copyToClipboard(text)
	case "tab":
		m.focusPane = focusCmdBar
		m.outputEnlarged = false
	case "esc":
		m.focusPane = m.lastFocusPane
		m.outputEnlarged = false
	}
	m.layoutViewports()
	return m, nil
}

// handleAboutModalKeys keeps update cancellation inside the modal lifecycle.
func (m mainModel) handleAboutModalKeys(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	if m.updateCommitting {
		return m, nil
	}
	switch msg.String() {
	case "u":
		return m.startUpdate()
	case "esc", "q", "ctrl+c":
		if m.updater != nil {
			m.updater.closeRequested = true
			m.updater.quitRequested = msg.String() != "esc"
			m.updater.cancel()
			m.updateStatus = "Cancelling update…"
			return m, nil
		}
		if msg.String() != "esc" {
			return m, tea.Quit
		}
		m.aboutModalOpen = false
		m.backdrop = nil
		return m, nil
	}
	return m, nil
}

// handleHostKeyModalKeys drives the SSH host-key approval popup. `y`/enter
// trusts the shown fingerprint (append to known_hosts, then silently retry the
// push); `n`/esc/q cancels, leaving the original failure in the output pane.
func (m mainModel) handleHostKeyModalKeys(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "y", "enter":
		p := m.hostKeyPrompt
		m.hostKeyModalOpen = false
		m.backdrop = nil
		m.running = true
		return m, tea.Batch(m.spinner.Tick, addKnownHost(p.keyscanLines, p.push))
	case "n", "esc", "q", "ctrl+c":
		m.hostKeyModalOpen = false
		m.backdrop = nil
		// Surface the original failure so the user sees why nothing happened.
		lines := commandEchoLines(m.hostKeyPrompt.push.short)
		lines = append(lines, "Host key not trusted — push canceled.")
		m.setOutputLines(lines)
		return m, nil
	}
	return m, nil
}

// handleAuthModalKeys drives the "remote needs input" popup shown for
// credential prompts (or when the host key couldn't be scanned). Enter hands
// the command to the real terminal via the pty handoff; esc/n/q cancels.
func (m mainModel) handleAuthModalKeys(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "enter":
		inv := m.authModalInv
		m.authModalOpen = false
		m.backdrop = nil
		m.running = true
		return m, executeHandoff(inv, true) // plain handoff: a herdr split pane, else clear the screen and take over the terminal
	case "n", "esc", "q", "ctrl+c":
		m.authModalOpen = false
		m.backdrop = nil
		lines := commandEchoLines(m.authModalInv.short)
		lines = append(lines, "Canceled.")
		m.setOutputLines(lines)
		return m, nil
	}
	return m, nil
}

// handleGlobalFlagsModalKeys drives the global-options modal ("g"), same
// spatial model as the main composer: ←→/h/l pick the checklist or docs
// column, ↑↓/j/k move within it, space toggles the highlighted flag, esc
// (or g) closes. Value-editing happens in the input bar after closing (see
// getActiveInputs).
func (m mainModel) handleGlobalFlagsModalKeys(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "ctrl+c", "q":
		return m, tea.Quit
	case "esc", "g":
		m.globalFlagsModalOpen = false
		m.backdrop = nil
		m.inv = m.buildInvocation()
		// Selections may have added/removed input-bar fields — resize now.
		m.layoutViewports()
		m.reclampAllScrolls()
		// A selected flag still needs its value typed: return to the last
		// composer pane (instead of the command bar / output / docs pane the
		// modal was opened from) so the input bar is one "i" away.
		if m.hasEmptyRequiredGlobalInput() && m.focusPane > focusFlags {
			m.focusPane = m.lastFocusPane
		}
		return m, nil
	case "right", "l":
		m.globalModalDocsFocus = true
	case "left", "h":
		m.globalModalDocsFocus = false
	case "down", "j":
		if m.globalModalDocsFocus {
			m.globalDocs.SetYOffset(m.globalDocs.YOffset() + 1)
		} else {
			m.globalFlagIdx = (m.globalFlagIdx + 1) % len(m.globalFlags)
			m.refreshGlobalDocs()
		}
	case "up", "k":
		if m.globalModalDocsFocus {
			if m.globalDocs.YOffset() > 0 {
				m.globalDocs.SetYOffset(m.globalDocs.YOffset() - 1)
			}
		} else {
			m.globalFlagIdx = (m.globalFlagIdx - 1 + len(m.globalFlags)) % len(m.globalFlags)
			m.refreshGlobalDocs()
		}
	case "space":
		if !m.globalModalDocsFocus {
			toggleFlagAt(m.globalFlags, m.globalFlagIdx, m.inputs)
			m.inv = m.buildInvocation()
		}
	case "pgdown":
		m.globalDocs.SetYOffset(m.globalDocs.YOffset() + 1)
	case "pgup":
		if m.globalDocs.YOffset() > 0 {
			m.globalDocs.SetYOffset(m.globalDocs.YOffset() - 1)
		}
	}
	return m, nil
}

// globalModalPoint converts terminal coordinates into the global-options
// modal's local coordinates. Events outside the modal are deliberately
// ignored so they cannot interact with the frozen backdrop.
func (m mainModel) globalModalPoint(x, y int) (int, int, bool) {
	modal := m.renderGlobalFlagsModal()
	modalW, modalH := lipgloss.Width(modal), lipgloss.Height(modal)
	originX := (m.width - modalW) / 2
	originY := (m.height - modalH) / 2
	localX, localY := x-originX, y-originY
	return localX, localY, localX >= 0 && localX < modalW && localY >= 0 && localY < modalH
}

func (m mainModel) handleGlobalFlagsModalMouse(msg tea.MouseWheelMsg) (tea.Model, tea.Cmd) {
	localX, _, inside := m.globalModalPoint(msg.X, msg.Y)
	if !inside {
		return m, nil
	}

	if localX >= globalListW+4 {
		m.globalModalDocsFocus = true
		if msg.Button == tea.MouseWheelUp && m.globalDocs.YOffset() > 0 {
			m.globalDocs.SetYOffset(m.globalDocs.YOffset() - 1)
		} else if msg.Button == tea.MouseWheelDown {
			m.globalDocs.SetYOffset(m.globalDocs.YOffset() + 1)
		}
		return m, nil
	}

	m.globalModalDocsFocus = false
	if len(m.globalFlags) == 0 {
		return m, nil
	}
	switch msg.Button {
	case tea.MouseWheelUp:
		m.globalFlagIdx = (m.globalFlagIdx - 1 + len(m.globalFlags)) % len(m.globalFlags)
		m.refreshGlobalDocs()
	case tea.MouseWheelDown:
		m.globalFlagIdx = (m.globalFlagIdx + 1) % len(m.globalFlags)
		m.refreshGlobalDocs()
	}
	return m, nil
}

func (m mainModel) handleGlobalFlagsModalClick(msg tea.MouseClickMsg) (tea.Model, tea.Cmd) {
	if msg.Button != tea.MouseLeft {
		return m, nil
	}
	localX, _, inside := m.globalModalPoint(msg.X, msg.Y)
	if !inside {
		return m, nil
	}

	listPaneW := globalListW + 4
	if localX >= listPaneW {
		m.globalModalDocsFocus = true
		return m, nil
	}

	// Any click in the checklist pane, including a flag row or empty space,
	// only moves focus to that pane. Flag selection remains keyboard-driven.
	m.globalModalDocsFocus = false
	return m, nil
}

// displayLines expands tabs to four spaces, matching lipgloss's default tab
// rendering (Style.maybeConvertTabs), so viewport width measurement and the
// rendered width agree and tab-indented lines cannot wrap into extra rows.
func displayLines(lines []string) []string {
	out := make([]string, len(lines))
	for i, line := range lines {
		out[i] = strings.ReplaceAll(line, "\t", "    ")
	}
	return out
}

// setOutputLines installs command output into the output pane: raw lines are
// kept for clipboard copying, while the viewport gets a tab-normalized display
// projection so measured and rendered widths agree. Scroll resets to the top.
func (m *mainModel) setOutputLines(lines []string) {
	m.outputLines = lines
	m.output.SetContentLines(displayLines(lines))
	m.output.SetXOffset(0)
	m.output.GotoTop()
}

func (m mainModel) outputWidth() int {
	width := 0
	for _, line := range displayLines(m.outputLines) {
		width = max(width, lipgloss.Width(line))
	}
	return width
}

func (m mainModel) maxXOffset() int {
	return max(0, m.outputWidth()-m.output.Width())
}

// clampScroll advances the scroll offset only when the cursor hits a viewport edge.
func clampScroll(scroll, sel, contentH int) int {
	if contentH <= 0 {
		return 0
	}
	if sel >= scroll+contentH {
		return sel - contentH + 1
	}
	if sel < scroll {
		return sel
	}
	return scroll
}

// reclampAllScrolls re-clamps every pane's scroll offset after paneH changes
// (e.g. when the input bar appears or disappears and shrinks the composer panes).
func (m *mainModel) reclampAllScrolls() {
	ch := m.paneH - 4
	m.catScroll = clampScroll(m.catScroll, m.catIdx, ch)
	m.cmdScroll = clampScroll(m.cmdScroll, m.cmdIdx, ch)
	m.subScroll = clampScroll(m.subScroll, m.subIdx, ch)

	flags := m.currentFlags()
	flagCh := ch - m.stickyGlobalCount()

	// Clamp to flagIdx+1 so the item below the cursor stays visible
	// (cursor sits one row above the bottom edge when a next item exists).
	peekIdx := m.flagIdx
	if m.flagIdx < len(flags)-1 {
		peekIdx++
	}
	m.flagScroll = clampScroll(m.flagScroll, peekIdx, flagCh)

	// Cap scroll so the list stays flush to the bottom — prevents empty
	// lines when the pane grows after untoggling a RequiresInput flag.
	if flagCh > 0 {
		if maxScroll := max(0, len(flags)-flagCh); m.flagScroll > maxScroll {
			m.flagScroll = maxScroll
		}
	}
}

// navigableFlagIndices returns the ascending indices of non-mandatory flags
// in flags — the only positions the FLAGS cursor may land on. Mandatory flags
// stay in the list as locked rows but are never focusable.
func navigableFlagIndices(flags []Flag) []int {
	idxs := make([]int, 0, len(flags))
	for i := range flags {
		if !flags[i].Mandatory {
			idxs = append(idxs, i)
		}
	}
	return idxs
}

func absInt(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

func nearestNavigable(idxs []int, target int) int {
	best := idxs[0]
	for _, i := range idxs[1:] {
		if absInt(i-target) < absInt(best-target) {
			best = i
		}
	}
	return best
}

// moveFlagIdx returns the flag index dir steps away through the navigable
// (non-mandatory) flags, wrapping at the ends; a stale flagIdx is first
// snapped to the nearest navigable index.
func moveFlagIdx(flags []Flag, flagIdx, dir int) int {
	idxs := navigableFlagIndices(flags)
	if len(idxs) == 0 {
		return flagIdx
	}
	pos := -1
	for i, x := range idxs {
		if x == flagIdx {
			pos = i
			break
		}
	}
	if pos < 0 {
		pos = 0
		for i, x := range idxs {
			if absInt(x-flagIdx) < absInt(idxs[pos]-flagIdx) {
				pos = i
			}
		}
	}
	return idxs[(pos+dir+len(idxs))%len(idxs)]
}

func (m *mainModel) hasNavigableFlags() bool {
	return len(navigableFlagIndices(m.currentFlags())) > 0
}

func (m *mainModel) enterFlagsPane() bool {
	idxs := navigableFlagIndices(m.currentFlags())
	if len(idxs) == 0 {
		return false
	}
	m.flagIdx = nearestNavigable(idxs, m.flagIdx)
	return true
}

func (m *mainModel) navigateDown() {
	ch := m.paneH - 4
	switch m.focusPane {
	case focusCategories:
		m.resetCurrentFlags()
		m.catIdx = (m.catIdx + 1) % len(m.categories)
		m.cmdIdx, m.subIdx, m.flagIdx = 0, 0, 0
		m.cmdScroll, m.subScroll, m.flagScroll = 0, 0, 0
		m.catScroll = clampScroll(m.catScroll, m.catIdx, ch)
	case focusCommands:
		cmds := m.currentCommands()
		m.resetCurrentFlags()
		m.cmdIdx = (m.cmdIdx + 1) % len(cmds)
		m.subIdx, m.flagIdx = 0, 0
		m.subScroll, m.flagScroll = 0, 0
		m.cmdScroll = clampScroll(m.cmdScroll, m.cmdIdx, ch)
	case focusSubcmds:
		subs := m.currentSubCommands()
		m.resetCurrentFlags()
		m.subIdx = (m.subIdx + 1) % len(subs)
		m.flagIdx = 0
		m.flagScroll = 0
		m.subScroll = clampScroll(m.subScroll, m.subIdx, ch)
	case focusFlags:
		flags := m.currentFlags()
		m.flagIdx = moveFlagIdx(flags, m.flagIdx, +1)
		m.flagScroll = clampScroll(m.flagScroll, m.flagIdx, ch-m.stickyGlobalCount())
	}
}

func (m *mainModel) navigateUp() {
	ch := m.paneH - 4
	switch m.focusPane {
	case focusCategories:
		m.resetCurrentFlags()
		m.catIdx = (m.catIdx - 1 + len(m.categories)) % len(m.categories)
		m.cmdIdx, m.subIdx, m.flagIdx = 0, 0, 0
		m.cmdScroll, m.subScroll, m.flagScroll = 0, 0, 0
		m.catScroll = clampScroll(m.catScroll, m.catIdx, ch)
	case focusCommands:
		cmds := m.currentCommands()
		m.resetCurrentFlags()
		m.cmdIdx = (m.cmdIdx - 1 + len(cmds)) % len(cmds)
		m.subIdx, m.flagIdx = 0, 0
		m.subScroll, m.flagScroll = 0, 0
		m.cmdScroll = clampScroll(m.cmdScroll, m.cmdIdx, ch)
	case focusSubcmds:
		subs := m.currentSubCommands()
		m.resetCurrentFlags()
		m.subIdx = (m.subIdx - 1 + len(subs)) % len(subs)
		m.flagIdx = 0
		m.flagScroll = 0
		m.subScroll = clampScroll(m.subScroll, m.subIdx, ch)
	case focusFlags:
		flags := m.currentFlags()
		m.flagIdx = moveFlagIdx(flags, m.flagIdx, -1)
		m.flagScroll = clampScroll(m.flagScroll, m.flagIdx, ch-m.stickyGlobalCount())
	}
}

// resetFlags deselects non-mandatory flags and blanks RequiresInput values.
// Shared by command/subcommand flags and m.globalFlags, so global options
// reset on the same triggers (navigation away, post-execution).
func resetFlags(flags []Flag, inputs map[string]textinput.Model) {
	for i := range flags {
		if !flags[i].Mandatory {
			flags[i].Selected = false
		}
		if flags[i].RequiresInput {
			if ti, ok := inputs[flags[i].Name]; ok {
				ti.SetValue("")
				inputs[flags[i].Name] = ti
			}
		}
	}
}

func (m *mainModel) resetCurrentFlags() {
	resetFlags(m.globalFlags, m.inputs)

	if len(m.categories) == 0 || m.catIdx >= len(m.categories) {
		return
	}
	if m.cmdIdx >= len(m.categories[m.catIdx].Commands) {
		return
	}
	cmd := &m.categories[m.catIdx].Commands[m.cmdIdx]

	if len(cmd.SubCmds) > 0 {
		if m.subIdx < len(cmd.SubCmds) {
			resetFlags(cmd.SubCmds[m.subIdx].Flags, m.inputs)
			for _, a := range cmd.SubCmds[m.subIdx].Args {
				if ti, ok := m.argInputs[a.Name]; ok {
					ti.SetValue("")
					m.argInputs[a.Name] = ti
				}
			}
		}
	} else {
		resetFlags(cmd.Flags, m.inputs)
		for _, a := range cmd.Args {
			if ti, ok := m.argInputs[a.Name]; ok {
				ti.SetValue("")
				m.argInputs[a.Name] = ti
			}
		}
	}
}

func (m mainModel) captureSnapshot() *commandSnapshot {
	snap := &commandSnapshot{
		catIdx:        m.catIdx,
		cmdIdx:        m.cmdIdx,
		subIdx:        m.subIdx,
		flagIdx:       m.flagIdx,
		composerPane:  m.lastFocusPane,
		selectedFlags: make(map[string]bool),
		inputValues:   make(map[string]string),
		argValues:     make(map[string]string),
	}
	for _, f := range m.currentFlags() {
		if f.Selected {
			snap.selectedFlags[f.Name] = true
		}
		if f.RequiresInput {
			if ti, ok := m.inputs[f.Name]; ok {
				snap.inputValues[f.Name] = ti.Value()
			}
		}
	}
	for _, f := range m.globalFlags {
		if f.Selected {
			snap.selectedFlags[f.Name] = true
		}
		if f.RequiresInput {
			if ti, ok := m.inputs[f.Name]; ok {
				snap.inputValues[f.Name] = ti.Value()
			}
		}
	}
	for _, a := range m.currentArgs() {
		if ti, ok := m.argInputs[a.Name]; ok {
			snap.argValues[a.Name] = ti.Value()
		}
	}
	return snap
}

func (m *mainModel) restoreLastCmd() {
	if m.lastCmd == nil {
		return
	}
	snap := m.lastCmd
	m.catIdx = snap.catIdx
	m.cmdIdx = snap.cmdIdx
	m.subIdx = snap.subIdx

	if len(m.categories) == 0 || m.catIdx >= len(m.categories) {
		return
	}
	cat := &m.categories[m.catIdx]
	if len(cat.Commands) == 0 || m.cmdIdx >= len(cat.Commands) {
		return
	}

	// Must mutate through the categories slice — currentFlags() returns value copies.
	cmd := &cat.Commands[m.cmdIdx]
	var flags *[]Flag
	if len(cmd.SubCmds) > 0 && snap.subIdx < len(cmd.SubCmds) {
		flags = &cmd.SubCmds[snap.subIdx].Flags
	} else {
		flags = &cmd.Flags
	}
	for i := range *flags {
		if !(*flags)[i].Mandatory {
			(*flags)[i].Selected = snap.selectedFlags[(*flags)[i].Name]
		}
	}
	for i := range m.globalFlags {
		if !m.globalFlags[i].Mandatory {
			m.globalFlags[i].Selected = snap.selectedFlags[m.globalFlags[i].Name]
		}
	}

	for name, val := range snap.inputValues {
		if ti, ok := m.inputs[name]; ok {
			ti.SetValue(val)
			m.inputs[name] = ti
		}
	}
	for name, val := range snap.argValues {
		if ti, ok := m.argInputs[name]; ok {
			ti.SetValue(val)
			m.argInputs[name] = ti
		}
	}

	m.focusPane = snap.composerPane
	m.flagIdx = snap.flagIdx
	m.clampIndices()
	m.clampFocusPane()
	m.layoutViewports()
	m.reclampAllScrolls()
	m.refreshDocs()
	m.inv = m.buildInvocation()
}

func (m *mainModel) toggleFlag() {
	if len(m.categories) == 0 || m.catIdx >= len(m.categories) {
		return
	}

	cat := &m.categories[m.catIdx]
	if len(cat.Commands) == 0 || m.cmdIdx >= len(cat.Commands) {
		return
	}

	cmd := &cat.Commands[m.cmdIdx]

	if len(cmd.SubCmds) > 0 {
		if m.subIdx >= len(cmd.SubCmds) {
			return
		}
		toggleFlagAt(cmd.SubCmds[m.subIdx].Flags, m.flagIdx, m.inputs)
	} else {
		toggleFlagAt(cmd.Flags, m.flagIdx, m.inputs)
	}
}

// toggleFlagAt toggles flags[idx].Selected (no-op if idx is out of range or
// the flag is Mandatory), lazily creates a textinput.Model in inputs when a
// RequiresInput flag becomes selected, and clears any other flag in the same
// slice that now conflicts with it. Shared by toggleFlag (command/subcommand
// flags) and the global-options modal (m.globalFlags).
func toggleFlagAt(flags []Flag, idx int, inputs map[string]textinput.Model) {
	if len(flags) == 0 || idx >= len(flags) || flags[idx].Mandatory {
		return
	}
	flags[idx].Selected = !flags[idx].Selected
	if !flags[idx].Selected {
		return
	}
	if flags[idx].RequiresInput {
		key := flags[idx].Name
		if _, exists := inputs[key]; !exists {
			ti := textinput.New()
			ti.Prompt = " "
			ti.Placeholder = "Enter " + key + "..."
			ti.CharLimit = 256
			inputs[key] = ti
		}
	}
	for i := range flags {
		if i != idx && flagsConflict(flags[idx], flags[i]) {
			flags[i].Selected = false
			if flags[i].RequiresInput {
				if ti, ok := inputs[flags[i].Name]; ok {
					ti.SetValue("")
					inputs[flags[i].Name] = ti
				}
			}
		}
	}
}

func (m *mainModel) clampIndices() {
	ch := m.paneH - 4
	if m.catIdx >= len(m.categories) {
		m.catIdx = len(m.categories) - 1
		m.catScroll = clampScroll(m.catScroll, m.catIdx, ch)
	}
	cmds := m.currentCommands()
	if m.cmdIdx >= len(cmds) {
		m.cmdIdx = max(0, len(cmds)-1)
		m.cmdScroll = clampScroll(m.cmdScroll, m.cmdIdx, ch)
	}
	subs := m.currentSubCommands()
	if m.subIdx >= len(subs) {
		m.subIdx = max(0, len(subs)-1)
		m.subScroll = clampScroll(m.subScroll, m.subIdx, ch)
	}
	flags := m.currentFlags()
	if m.flagIdx >= len(flags) {
		m.flagIdx = max(0, len(flags)-1)
	}
	if idxs := navigableFlagIndices(flags); len(idxs) > 0 {
		m.flagIdx = nearestNavigable(idxs, m.flagIdx)
	}
	m.flagScroll = clampScroll(m.flagScroll, m.flagIdx, ch)
}

func (m mainModel) currentCommands() []Command {
	if len(m.categories) == 0 {
		return nil
	}
	if m.catIdx >= len(m.categories) {
		return nil
	}
	return m.categories[m.catIdx].Commands
}

func (m mainModel) currentSubCommands() []SubCommand {
	cmds := m.currentCommands()
	if len(cmds) == 0 || m.cmdIdx >= len(cmds) {
		return nil
	}
	return cmds[m.cmdIdx].SubCmds
}

func (m *mainModel) currentFlags() []Flag {
	cmds := m.currentCommands()
	if len(cmds) == 0 || m.cmdIdx >= len(cmds) {
		return nil
	}
	cmd := cmds[m.cmdIdx]

	if len(cmd.SubCmds) > 0 {
		if m.subIdx < len(cmd.SubCmds) {
			return cmd.SubCmds[m.subIdx].Flags
		}
		return nil
	}
	return cmd.Flags
}

func (m *mainModel) currentRequiredFlagGroup() []string {
	cmds := m.currentCommands()
	if len(cmds) == 0 || m.cmdIdx >= len(cmds) {
		return nil
	}
	cmd := cmds[m.cmdIdx]

	if len(cmd.SubCmds) > 0 {
		if m.subIdx < len(cmd.SubCmds) {
			return cmd.SubCmds[m.subIdx].RequiredFlagGroup
		}
		return nil
	}
	return cmd.RequiredFlagGroup
}

// jjInvocation is one composed command in the two forms it is needed in: the
// literal argv handed to the process (input values exactly as typed, never
// shell-parsed) and the readable text shown in the command bar, clipboard and
// output echo. Display quoting (Flag.NeedsQuotes) is presentation-only and
// never reaches argv.
type jjInvocation struct {
	commandIndex int      // index of the primary command in argv, after global options
	argv         []string // "jj" plus its literal arguments
	short        string   // display using command/flag aliases where shorter
	long         string   // display always using full names (clipboard)
}

// execArgv returns the argv to launch for the captured-output path, forcing
// colour: that run is a pipe, not a tty, and jj defaults to no colour there.
func (inv jjInvocation) execArgv() []string {
	if len(inv.argv) == 0 || inv.argv[0] != "jj" {
		return inv.argv
	}
	argv := make([]string, 0, len(inv.argv)+1)
	argv = append(argv, "jj", "--color=always")
	return append(argv, inv.argv[1:]...)
}

// buildInvocation composes the current selection into literal argv plus the
// short (aliased) and long (full-name) display strings.
func (m mainModel) buildInvocation() jjInvocation {
	globalArgs, globalShort, globalLong := m.selectedGlobalFlagParts()

	argv := append([]string{"jj"}, globalArgs...)

	cmds := m.currentCommands()
	if len(cmds) == 0 || m.cmdIdx >= len(cmds) {
		shortParts := append([]string{"jj"}, globalShort...)
		longParts := append([]string{"jj"}, globalLong...)
		return jjInvocation{
			argv:  argv,
			short: strings.Join(shortParts, " "),
			long:  strings.Join(longParts, " "),
		}
	}

	cmd := cmds[m.cmdIdx]

	shortName := cmd.Name
	if cmd.Alias != "" && len(cmd.Alias) < len(cmd.Name) {
		shortName = cmd.Alias
	}
	shortParts := append([]string{"jj"}, globalShort...)
	shortParts = append(shortParts, shortName)
	longParts := append([]string{"jj"}, globalLong...)
	longParts = append(longParts, cmd.Name)
	argv = append(argv, strings.Fields(cmd.Name)...)

	flagsBeforeArgs := false
	if len(cmd.SubCmds) > 0 && m.subIdx < len(cmd.SubCmds) {
		sub := cmd.SubCmds[m.subIdx]
		longPart := sub.Value
		if longPart == "" {
			longPart = sub.Name
		}
		shortPart := longPart
		if sub.Alias != "" && len(sub.Alias) < len(longPart) {
			shortPart = sub.Alias
		}
		shortParts = append(shortParts, shortPart)
		longParts = append(longParts, longPart)
		// Catalog syntax can contain several tokens (e.g. "-k revsets"
		// or "backend name"); user input values are kept literal below.
		argv = append(argv, strings.Fields(longPart)...)
		flagsBeforeArgs = sub.FlagsBeforeArgs
	}

	// Positional args come before flags by default, matching how jj commands
	// are naturally written (e.g. `jj tag set v0.2.0 --to @-`, not the
	// reverse). Optional args are simply omitted when empty, letting jj apply
	// its own default (e.g. @). A subcommand with FlagsBeforeArgs (config set)
	// reverses this so its target flag (--user/--repo/--workspace) precedes the
	// NAME/VALUE args, which is how jj parses it.
	appendArgs := func() {
		for _, a := range m.currentArgs() {
			if val := m.argInputs[a.Name].Value(); val != "" {
				// Variadic args ([NAME]...) accept several space-separated
				// values in one field (e.g. `jj new @ main`, `bookmark create
				// foo bar`), matching the pre-structured behavior; each becomes
				// its own argv element. Non-variadic positional args keep the
				// value literal — a space stays part of one argument.
				vals := []string{val}
				if a.Variadic {
					vals = strings.Fields(val)
				}
				argv = append(argv, vals...)
				shortParts = append(shortParts, strings.Join(vals, " "))
				longParts = append(longParts, strings.Join(vals, " "))
			}
		}
	}
	appendFlags := func() {
		for _, f := range m.currentFlags() {
			if f.Selected {
				if f.Value != "" {
					argv = append(argv, f.Value)
					shortParts = append(shortParts, flagExecForm(f))
					longParts = append(longParts, flagBarForm(f))
				}
				if f.RequiresInput {
					val := m.inputs[f.Name].Value()
					if val != "" {
						argv = append(argv, val)
						shortParts = append(shortParts, displayValue(f, val))
						longParts = append(longParts, displayValue(f, val))
					}
				}
			}
		}
	}

	if flagsBeforeArgs {
		appendFlags()
		appendArgs()
	} else {
		appendArgs()
		appendFlags()
	}

	return jjInvocation{
		commandIndex: 1 + len(globalArgs),
		argv:         argv,
		short:        strings.Join(shortParts, " "),
		long:         strings.Join(longParts, " "),
	}
}

// displayValue renders an input value for the command bar / clipboard only.
// NeedsQuotes flags (commit messages, author strings) read better quoted; the
// quotes are never part of the executed argument.
func displayValue(f Flag, val string) string {
	if f.NeedsQuotes {
		return "\"" + val + "\""
	}
	return val
}

// selectedGlobalFlagParts renders the currently-selected global flags (and
// their input values) as literal args plus their exec and bar display forms.
// buildInvocation splices these in right after "jj", before the subcommand,
// since jj requires global options to precede it.
func (m mainModel) selectedGlobalFlagParts() (args, short, long []string) {
	for _, f := range m.globalFlags {
		if !f.Selected {
			continue
		}
		if f.Value != "" {
			args = append(args, f.Value)
			short = append(short, flagExecForm(f))
			long = append(long, flagBarForm(f))
		}
		if f.RequiresInput {
			val := m.inputs[f.Name].Value()
			if val != "" {
				args = append(args, val)
				short = append(short, displayValue(f, val))
				long = append(long, displayValue(f, val))
			}
		}
	}
	return
}

// outputEnlargedActive reports whether the output pane should render enlarged.
// The flag is cleared on every path out of the pane, so also checking current
// focus guards against a stale flag reappearing on refocus; docsEnlargedActive
// mirrors this for the docs pane.
func (m mainModel) outputEnlargedActive() bool {
	return m.outputEnlarged && m.focusPane == focusOutput
}

func (m mainModel) docsEnlargedActive() bool {
	return m.docsEnlarged && m.focusPane == focusDocs
}

// exitOutput returns focus to the last composer pane and clears the output
// pane's enlarged state — the shared toggle-out action for both "o" and "O".
func (m mainModel) exitOutput() (tea.Model, tea.Cmd) {
	m.focusPane = m.lastFocusPane
	m.outputEnlarged = false
	m.layoutViewports()
	return m, nil
}

// exitDocs returns focus to the last composer pane and clears the docs
// pane's enlarged state — the shared toggle-out action for both "d" and "D".
func (m mainModel) exitDocs() (tea.Model, tea.Cmd) {
	m.focusPane = m.lastFocusPane
	m.docsEnlarged = false
	m.layoutViewports()
	m.refreshDocs()
	return m, nil
}

// docsContentDims returns the width/height for m.docs' viewport given the
// docs box's outer width and total height (title box = 3 rows). Shared by
// layoutViewports() and renderDescriptionBar() so they can't drift apart
// the way output's sizing once did (see AGENTS.md "Known fragile points").
func docsContentDims(width, barHeight int) (w, h int) {
	w = width - inactiveContentBorderStyle.GetHorizontalFrameSize() - scrollbarW - scrollbarGapW
	h = barHeight - 3 - inactiveContentBorderStyle.GetVerticalFrameSize()
	if w < 1 {
		w = 1
	}
	if h < 1 {
		h = 1
	}
	return
}

// paneRows returns the left column's row boundaries: composer [0, composerH),
// inputs box [composerH, docsTop), docs bar [docsTop, bottom), command bar at
// bottom. View(), layoutViewports() and mouse hit-testing all read from here
// so the drawn and clickable layouts can't drift apart (they once did, and
// clicks on the inputs box landed on the docs pane).
//
// composerH is a pure function of bottom/maxInputsHt — never of the active
// inputs — so it never resizes during navigation or flag toggling; the docs
// bar (last, and the only flexible section) absorbs the slack instead of
// leaving a gap.
func (m mainModel) paneRows() (composerH, docsTop, bottom int) {
	// 5 cmdBar + 1 helpBar, minus the update status row when it's shown.
	bottom = max(6, m.height-6-m.frameUpdateRowHeight())

	composerBudget := max(6, bottom-m.maxInputsHt)
	composerH = composerBudget / 2

	docsTop = composerH
	if n := len(m.getActiveCombined()); n > 0 {
		docsTop = composerH + n + 2 // + border
	}
	return
}

func (m *mainModel) layoutViewports() {
	if m.outputEnlargedActive() {
		height := m.height - 6 - m.frameUpdateRowHeight()
		outputW, outputH := m.outputViewportDims(m.width, height)
		m.output.SetWidth(outputW)
		m.output.SetHeight(outputH)
		m.output.SetXOffset(m.output.XOffset()) // re-clamp after width change
		return
	}

	if m.docsEnlargedActive() {
		height := max(6, m.height-6-m.frameUpdateRowHeight())
		docsW, docsH := docsContentDims(m.width, height)
		m.docs.SetWidth(docsW)
		m.docs.SetHeight(docsH)
		return
	}

	leftWidth, rightWidth := m.getLayoutWidths()

	combined := m.getActiveCombined()
	composerH, docsTop, outputHeight := m.paneRows()

	outputW, outputH := m.outputViewportDims(rightWidth, outputHeight)
	m.output.SetWidth(outputW)
	m.output.SetHeight(outputH)
	m.output.SetXOffset(m.output.XOffset()) // re-clamp after width change

	m.paneH = composerH

	// Docs viewport: fits inside the description bar's content box (title
	// box + border consume 3 rows, handled by docsContentDims).
	docsW, docsH := docsContentDims(leftWidth, outputHeight-docsTop)
	m.docs.SetWidth(docsW)
	m.docs.SetHeight(docsH)

	// Size each input field to fill the remaining box width so text can
	// scroll all the way to the border instead of stopping at a fixed width.
	_, bodyWidth := barWidths(leftWidth)
	boxContentWidth := max(1, bodyWidth-2) // shared frame geometry, plus content padding
	for _, item := range combined {
		ti := m.getInput(item)
		// ponytail: -1 margin works around a bubbles textinput off-by-one; see
		// AGENTS.md "Known fragile points".
		avail := max(1, boxContentWidth-inputPromptWidth(item.Label)-lipgloss.Width(ti.Prompt)-1)
		ti.SetWidth(avail)
		m.setInput(item, ti)
	}
}

// outputViewportDims returns the output viewport dimensions inside a pane. A
// horizontal scrollbar consumes the bottom row only while output overflows.
func (m mainModel) outputViewportDims(width, height int) (w, h int) {
	w = width - 4 - scrollbarW - scrollbarGapW
	h = height - 4 // title box (3) + content bottom border (1)
	if w < 1 {
		w = 1
	}
	if h < 1 {
		h = 1
	}
	if m.outputWidth() > w && h > 1 {
		h--
	}
	return
}

func (m *mainModel) clampFocusPane() {
	if m.focusPane == focusFlags && !m.hasNavigableFlags() {
		m.focusPane = focusCommands
	}
	if m.focusPane == focusSubcmds && len(m.currentSubCommands()) == 0 {
		m.focusPane = focusCommands
	}
}

// flagsConflict reports whether a and b cannot be selected together, checking
// both directions so a one-sided declaration still works.
func flagsConflict(a, b Flag) bool {
	return slices.Contains(a.ConflictingFlags, b.Value) || slices.Contains(b.ConflictingFlags, a.Value)
}

func isConflicted(f Flag, flags []Flag) bool {
	for _, other := range flags {
		if other.Selected && flagsConflict(f, other) {
			return true
		}
	}
	return false
}

// isRequiredGroupFlag reports whether f belongs to the current command's
// RequiredFlagGroup while that group is still unsatisfied.
func isRequiredGroupFlag(m mainModel, f Flag) bool {
	if !m.requiredFlagGroupUnsatisfied() {
		return false
	}
	return slices.Contains(m.currentRequiredFlagGroup(), f.Value)
}

func (m mainModel) hasEmptyRequiredFlagInput() bool {
	for _, f := range m.currentFlags() {
		if f.Selected && f.RequiresInput && m.inputs[f.Name].Value() == "" {
			return true
		}
	}
	return false
}

// selectedGlobalCount returns how many global flags are currently selected.
func (m mainModel) selectedGlobalCount() int {
	n := 0
	for _, f := range m.globalFlags {
		if f.Selected {
			n++
		}
	}
	return n
}

// stickyGlobalCount returns how many rows the pinned global-flag header
// occupies in the FLAGS pane: the selected count, capped so at least one
// command-flag row always survives (the last pinned row becomes a "◆ +N more"
// summary — see renderPane). flagScroll and flagIdx index command flags only,
// so every scroll window is shrunk by this count. Single source of truth for
// the view and the scroll math.
func (m mainModel) stickyGlobalCount() int {
	ch := max(1, m.paneH-4)
	return min(m.selectedGlobalCount(), max(0, ch-1))
}

// hasEmptyRequiredGlobalInput reports whether any selected global flag that
// RequiresInput has an empty value — part of hasIncompleteInputs, blocking
// finalize-to-command-bar the same way empty command-flag inputs do.
func (m mainModel) hasEmptyRequiredGlobalInput() bool {
	for _, f := range m.globalFlags {
		if f.Selected && f.RequiresInput && m.inputs[f.Name].Value() == "" {
			return true
		}
	}
	return false
}

func (m mainModel) hasEmptyRequiredArg() bool {
	for _, a := range m.getRequiredArgs() {
		if m.argInputs[a.Name].Value() == "" {
			return true
		}
	}
	return false
}

// requiredFlagGroupUnsatisfied reports whether the current command declares a
// RequiredFlagGroup and none of its member flags are currently selected.
func (m mainModel) requiredFlagGroupUnsatisfied() bool {
	group := m.currentRequiredFlagGroup()
	if len(group) == 0 {
		return false
	}
	for _, f := range m.currentFlags() {
		if f.Selected && slices.Contains(group, f.Value) {
			return false
		}
	}
	return true
}

func (m mainModel) hasIncompleteInputs() bool {
	return m.hasEmptyRequiredFlagInput() || m.hasEmptyRequiredGlobalInput() || m.hasEmptyRequiredArg() || m.requiredFlagGroupUnsatisfied()
}

func (m mainModel) selectedFlagValue(value string) string {
	for _, f := range m.currentFlags() {
		if f.Value == value && f.Selected {
			return strings.TrimSpace(m.inputs[f.Name].Value())
		}
	}
	return ""
}

func (m mainModel) isFlagSelected(value string) bool {
	for _, f := range m.currentFlags() {
		if f.Value == value && f.Selected {
			return true
		}
	}
	return false
}

// isInteractiveInvocation reports whether the composed command will open an
// editor, diff picker, or merge tool, and must therefore run through the
// tea.ExecProcess TTY handoff instead of CombinedOutput (which would hang).
func (m mainModel) isInteractiveInvocation() bool {
	cmds := m.currentCommands()
	if len(cmds) == 0 || m.cmdIdx >= len(cmds) {
		return false
	}
	cmd := cmds[m.cmdIdx]

	// converge prompts by default; --no-interactive opts out. Handle this
	// before static markers so a catalog marker cannot override the opt-out.
	if cmd.Name == "converge" {
		return !m.isFlagSelected("--no-interactive")
	}

	// Statically interactive command or subcommand (diffedit, arrange,
	// config edit, sparse edit, ...).
	if cmd.Interactive {
		return true
	}
	if len(cmd.SubCmds) > 0 && m.subIdx < len(cmd.SubCmds) && cmd.SubCmds[m.subIdx].Interactive {
		return true
	}

	// A selected interactivity-triggering flag (-i on commit/split/squash).
	for _, f := range m.currentFlags() {
		if f.Selected && f.Interactive {
			return true
		}
	}

	// Interactive-unless commands: these fall back to an editor or picker
	// when their non-interactive inputs are absent.
	switch cmd.Name {
	case "describe", "commit":
		// No message → jj opens $EDITOR for one. --stdin supplies the
		// description without an editor, so it is direct.
		return m.selectedFlagValue("-m") == "" && !m.isFlagSelected("--stdin")
	case "squash":
		// No -m and no --use-destination-message → jj may open $EDITOR to
		// combine the source and destination descriptions. -k (--keep-emptied)
		// keeps the source revision alive, so jj never needs to combine
		// descriptions and never prompts, regardless of -m.
		return m.selectedFlagValue("-m") == "" && !m.isFlagSelected("-u") && !m.isFlagSelected("-k")
	case "resolve":
		// Bare resolve runs the merge tool; -l (--list) only prints conflicts.
		return !m.isFlagSelected("-l")
	case "split":
		// Paths select the changes non-interactively, but without -m jj may
		// still open $EDITOR asking for a description.
		return strings.TrimSpace(m.argInputs["FILESETS"].Value()) == "" ||
			m.selectedFlagValue("-m") == ""
	}
	return false
}

func flashTimer() tea.Cmd {
	return tea.Tick(400*time.Millisecond, func(time.Time) tea.Msg {
		return clearValidationFlashMsg{}
	})
}

func copyFlashTimer() tea.Cmd {
	return tea.Tick(1500*time.Millisecond, func(time.Time) tea.Msg {
		return clearCopyFlashMsg{}
	})
}

// commandEchoLines returns the "❯ cmd args" header line plus a following
// blank line, as shown at the top of the output pane after any command run.
// Takes display text (jjInvocation.short), never the literal argv — this is
// presentation only.
func commandEchoLines(display string) []string {
	cmdParts := strings.SplitN(display, " ", 2)
	cmdLine := promptStyle.Render("❯") + " " + promptCmdStyle.Render(cmdParts[0])
	if len(cmdParts) > 1 {
		cmdLine += " " + cmdParts[1]
	}
	return []string{cmdLine, ""}
}

func stripANSI(s string) string {
	var out strings.Builder
	runes := []rune(s)
	for i := 0; i < len(runes); {
		if runes[i] == '\x1b' && i+1 < len(runes) && runes[i+1] == '[' {
			j := i + 2
			for j < len(runes) && !((runes[j] >= 'A' && runes[j] <= 'Z') || (runes[j] >= 'a' && runes[j] <= 'z')) {
				j++
			}
			if j < len(runes) {
				j++
			}
			i = j
		} else {
			out.WriteRune(runes[i])
			i++
		}
	}
	return out.String()
}

func initMandatoryFlagInputs(flags []Flag, inputs map[string]textinput.Model) {
	// Mandatory flags always appear first in the list.
	sort.SliceStable(flags, func(i, j int) bool {
		return flags[i].Mandatory && !flags[j].Mandatory
	})
	for i := range flags {
		if flags[i].Mandatory && flags[i].RequiresInput {
			// ponytail: iterate by index so Selected=true writes back to the slice
			flags[i].Selected = true
			if _, exists := inputs[flags[i].Name]; !exists {
				ti := textinput.New()
				ti.Prompt = " "
				ti.Placeholder = "Enter " + flags[i].Name + "..."
				ti.CharLimit = 256
				inputs[flags[i].Name] = ti
			}
		}
	}
}

// maxInputsHeight finds the most pre-selected inputs (args + mandatory-input
// flags) any single command/subcommand has at startup, so the composer layout
// reserves a floor height that absorbs pure-navigation jitter without
// resizing. Toggling extra optional inputs with space can still grow past it.
func maxInputsHeight(cats []Category) int {
	maxN := 0
	consider := func(args []Arg, flags []Flag) {
		n := len(args)
		for _, f := range flags {
			if f.Mandatory && f.RequiresInput {
				n++
			}
		}
		if n > maxN {
			maxN = n
		}
	}
	for _, cat := range cats {
		for _, cmd := range cat.Commands {
			if len(cmd.SubCmds) > 0 {
				for _, sub := range cmd.SubCmds {
					consider(sub.Args, sub.Flags)
				}
			} else {
				consider(cmd.Args, cmd.Flags)
			}
		}
	}
	if maxN == 0 {
		return 0
	}
	return maxN + 2 // border/padding, matches the existing len(combined)+2
}

func (m *mainModel) getActiveInputs() []*Flag {
	var active []*Flag
	if len(m.categories) > 0 && m.catIdx < len(m.categories) {
		cat := &m.categories[m.catIdx]
		if len(cat.Commands) > 0 && m.cmdIdx < len(cat.Commands) {
			cmd := &cat.Commands[m.cmdIdx]
			if len(cmd.SubCmds) > 0 {
				if m.subIdx < len(cmd.SubCmds) {
					for i := range cmd.SubCmds[m.subIdx].Flags {
						if cmd.SubCmds[m.subIdx].Flags[i].Selected && cmd.SubCmds[m.subIdx].Flags[i].RequiresInput {
							active = append(active, &cmd.SubCmds[m.subIdx].Flags[i])
						}
					}
				}
			} else {
				for i := range cmd.Flags {
					if cmd.Flags[i].Selected && cmd.Flags[i].RequiresInput {
						active = append(active, &cmd.Flags[i])
					}
				}
			}
		}
	}
	// Selected global flags that take a value are edited in the same input
	// bar as command inputs — the global-options modal has no editing mode.
	for i := range m.globalFlags {
		if m.globalFlags[i].Selected && m.globalFlags[i].RequiresInput {
			active = append(active, &m.globalFlags[i])
		}
	}
	return active
}

func (m mainModel) currentArgs() []Arg {
	cmds := m.currentCommands()
	if len(cmds) == 0 || m.cmdIdx >= len(cmds) {
		return nil
	}
	cmd := cmds[m.cmdIdx]
	if len(cmd.SubCmds) > 0 {
		if m.subIdx < len(cmd.SubCmds) {
			return cmd.SubCmds[m.subIdx].Args
		}
		return nil
	}
	return cmd.Args
}

func (m mainModel) getRequiredArgs() []Arg {
	var req []Arg
	for _, a := range m.currentArgs() {
		if a.Required {
			req = append(req, a)
		}
	}
	return req
}

// getActiveCombined returns positional args and selected flag inputs, ordered
// required-before-optional and, within each tier, flags-before-args, so a
// mandatory flag always precedes an optional arg and args read as the trailing,
// lowest-priority fields. Optional args are included so the user can supply a
// value, but only required ones are validated. Arg inputs are lazy-initialized
// here (safe from a value receiver: maps are reference types).
func (m mainModel) getActiveCombined() []InputItem {
	var requiredFlags, requiredArgs, optionalFlags, optionalArgs []InputItem

	for _, a := range m.currentArgs() {
		if _, exists := m.argInputs[a.Name]; !exists {
			ti := textinput.New()
			ti.Prompt = " "
			placeholder := "enter " + strings.ToLower(a.Name)
			if !a.Required {
				placeholder += " (optional)"
			}
			ti.Placeholder = placeholder + "..."
			ti.CharLimit = 256
			m.argInputs[a.Name] = ti
		}
		label := a.Name
		if i := strings.IndexByte(label, '['); i != -1 {
			label = label[:i]
		}
		item := InputItem{Name: a.Name, Label: label, IsArg: true}
		if a.Required {
			requiredArgs = append(requiredArgs, item)
		} else {
			optionalArgs = append(optionalArgs, item)
		}
	}
	for _, f := range m.getActiveInputs() {
		item := InputItem{Name: f.Name, Label: f.Name, IsArg: false}
		if f.Mandatory {
			requiredFlags = append(requiredFlags, item)
		} else {
			optionalFlags = append(optionalFlags, item)
		}
	}

	items := append(requiredFlags, requiredArgs...)
	items = append(items, optionalFlags...)
	items = append(items, optionalArgs...)
	return items
}

// focusInput moves focus to inputs-box row idx (clamped). Blurs the previously
// focused field; nil when there is nothing to fill in.
func (m *mainModel) focusInput(idx int) tea.Cmd {
	combined := m.getActiveCombined()
	if len(combined) == 0 {
		return nil
	}
	if idx < 0 {
		idx = 0
	}
	if idx >= len(combined) {
		idx = len(combined) - 1
	}

	if m.focusPane == focusInputs {
		old := combined[min(m.focusedInputIdx, len(combined)-1)]
		ti := m.getInput(old)
		ti.Blur()
		m.setInput(old, ti)
	} else if m.focusPane <= focusFlags {
		m.lastFocusPane = m.focusPane
	}

	m.focusPane = focusInputs
	m.focusedInputIdx = idx
	item := combined[idx]
	ti := m.getInput(item)
	cmd := ti.Focus()
	m.setInput(item, ti)
	return cmd
}

func (m mainModel) handleInputKeys(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	combined := m.getActiveCombined()
	if len(combined) == 0 {
		m.focusPane = m.lastFocusPane
		return m, nil
	}
	if m.focusedInputIdx >= len(combined) {
		m.focusedInputIdx = len(combined) - 1
	}
	cur := combined[m.focusedInputIdx]

	// Picker handling
	if m.sortKeyPickerOpen {
		switch msg.String() {
		case "up":
			if m.pickerFocusedIdx > 0 {
				m.pickerFocusedIdx--
			}
			return m, nil
		case "down":
			if m.pickerFocusedIdx < len(m.pickerAllEntries)-1 {
				m.pickerFocusedIdx++
			}
			return m, nil
		case "space":
			if len(m.pickerAllEntries) == 0 {
				return m, nil
			}
			entry := m.pickerAllEntries[m.pickerFocusedIdx]
			curDir := m.pickerSelection[entry.Canonical]
			var newDir Direction
			switch curDir {
			case DirUnselected:
				newDir = DirAscending
			case DirAscending:
				newDir = DirDescending
			case DirDescending:
				newDir = DirUnselected
			}
			if newDir == DirUnselected {
				// Deselect: remove from map and order slice
				delete(m.pickerSelection, entry.Canonical)
				// remove from pickerOrder
				for i, c := range m.pickerOrder {
					if c == entry.Canonical {
						m.pickerOrder = append(m.pickerOrder[:i], m.pickerOrder[i+1:]...)
						break
					}
				}
			} else {
				// Select or change direction
				m.pickerSelection[entry.Canonical] = newDir
				// If not already in order, append
				found := false
				for _, c := range m.pickerOrder {
					if c == entry.Canonical {
						found = true
						break
					}
				}
				if !found {
					m.pickerOrder = append(m.pickerOrder, entry.Canonical)
				}
			}
			return m, nil
		case "enter":
			// confirm selection
			var sels []ChoiceSelection
			for _, canon := range m.pickerOrder {
				if dir, ok := m.pickerSelection[canon]; ok && dir != DirUnselected {
					if entry, ok2 := m.pickerProvider.Entries[canon]; ok2 {
						sels = append(sels, ChoiceSelection{Entry: entry, Direction: dir})
					}
				}
			}
			formatted := ""
			if m.pickerProvider != nil {
				formatted = m.pickerProvider.Format(sels)
			}
			if ti, ok := m.inputs[m.pickerInputName]; ok {
				ti.SetValue(formatted)
				m.inputs[m.pickerInputName] = ti
			} else {
				ti := textinput.New()
				ti.SetValue(formatted)
				m.inputs[m.pickerInputName] = ti
			}
			// Close picker and refocus the underlying sort input
			m.sortKeyPickerOpen = false
			m.backdrop = nil
			// Find the input index for the picker input name
			combined := m.getActiveCombined()
			idx := -1
			for i, item := range combined {
				if item.Name == m.pickerInputName && !item.IsArg {
					idx = i
					break
				}
			}
			if idx >= 0 {
				m.focusPane = focusInputs
				m.focusedInputIdx = idx
				item := combined[idx]
				ti := m.getInput(item)
				cmd := ti.Focus()
				m.setInput(item, ti)
				m.inv = m.buildInvocation()
				return m, cmd
			}
			m.inv = m.buildInvocation()
			return m, nil
		case "esc":
			// cancel picker
			// Cancel picker and refocus the underlying sort input
			m.sortKeyPickerOpen = false
			m.backdrop = nil
			combined := m.getActiveCombined()
			idx := -1
			for i, item := range combined {
				if item.Name == m.pickerInputName && !item.IsArg {
					idx = i
					break
				}
			}
			if idx >= 0 {
				m.focusPane = focusInputs
				m.focusedInputIdx = idx
				item := combined[idx]
				ti := m.getInput(item)
				cmd := ti.Focus()
				m.setInput(item, ti)
				m.inv = m.buildInvocation()
				return m, cmd
			}
			m.inv = m.buildInvocation()
			return m, nil
		}
		// ignore other keys while picker open
		return m, nil
	}

	// Activation of picker
	if msg.String() == ";" {
		// open picker if current input is a SORT_KEY flag
		for _, f := range m.currentFlags() {
			if f.Name == cur.Name && f.InputType == "SORT_KEY" {
				provider := GetChoiceProvider("SORT_KEY")
				if provider == nil {
					break
				}
				m.freezeBackdrop()
				m.sortKeyPickerOpen = true
				m.pickerProvider = provider
				// collect entries sorted by canonical
				entries := make([]*ChoiceEntry, 0, len(provider.Entries))
				for _, e := range provider.Entries {
					entries = append(entries, e)
				}
				sort.SliceStable(entries, func(i, j int) bool { return entries[i].Canonical < entries[j].Canonical })
				m.pickerAllEntries = entries
				// init selection map from current input value
				m.pickerSelection = make(map[string]Direction)
				var parsedSels []ChoiceSelection
				if ti, ok := m.inputs[f.Name]; ok {
					raw := ti.Value()
					parsedSels = provider.Parse(raw)
					for _, sel := range parsedSels {
						m.pickerSelection[sel.Entry.Canonical] = sel.Direction
					}
				}
				// Preserve selection order as parsed
				m.pickerOrder = []string{}
				for _, sel := range parsedSels {
					m.pickerOrder = append(m.pickerOrder, sel.Entry.Canonical)
				}
				m.pickerFocusedIdx = 0
				m.pickerInputName = f.Name
				return m, nil
			}
		}
	}

	// Existing input handling
	switch msg.String() {
	case "esc":
		ti := m.getInput(cur)
		ti.Blur()
		m.setInput(cur, ti)
		m.focusPane = m.lastFocusPane
		m.inv = m.buildInvocation()
		return m, nil
	case "up":
		if m.focusedInputIdx > 0 {
			oldTi := m.getInput(cur)
			oldTi.Blur()
			m.setInput(cur, oldTi)

			m.focusedInputIdx--

			newItem := combined[m.focusedInputIdx]
			newTi := m.getInput(newItem)
			cmd := newTi.Focus()
			m.setInput(newItem, newTi)

			m.inv = m.buildInvocation()
			return m, cmd
		}
		return m, nil
	case "down":
		if m.focusedInputIdx < len(combined)-1 {
			oldTi := m.getInput(cur)
			oldTi.Blur()
			m.setInput(cur, oldTi)

			m.focusedInputIdx++

			newItem := combined[m.focusedInputIdx]
			newTi := m.getInput(newItem)
			cmd := newTi.Focus()
			m.setInput(newItem, newTi)

			m.inv = m.buildInvocation()
			return m, cmd
		}
		return m, nil
	case "enter":
		oldTi := m.getInput(cur)
		oldTi.Blur()
		m.setInput(cur, oldTi)
		m.focusedInputIdx = (m.focusedInputIdx + 1) % len(combined)
		newItem := combined[m.focusedInputIdx]
		newTi := m.getInput(newItem)
		cmd := newTi.Focus()
		m.setInput(newItem, newTi)
		m.inv = m.buildInvocation()
		return m, cmd
	case "tab":
		if m.hasIncompleteInputs() {
			m.validationFlash = true
			return m, flashTimer()
		}
		m.focusPane = focusCmdBar
		m.inv = m.buildInvocation()
		return m, nil
	}

	// Block ordinary character input for SORT_KEY inputs; picker handles its own keys.
	if !cur.IsArg {
		for _, f := range m.currentFlags() {
			if f.Name == cur.Name && f.InputType == "SORT_KEY" {
				return m, nil
			}
		}
	}
	ti := m.getInput(cur)
	var cmd tea.Cmd
	ti, cmd = ti.Update(msg)
	m.setInput(cur, ti)
	m.inv = m.buildInvocation()
	return m, cmd
}

// --- Docs pane --------------------------------------------------------------

func (m mainModel) handleDocsKeys(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "down", "j":
		m.docs.SetYOffset(m.docs.YOffset() + 1)
	case "up", "k":
		if m.docs.YOffset() > 0 {
			m.docs.SetYOffset(m.docs.YOffset() - 1)
		}
	case "c":
		text := m.docsContentPlain()
		return m, copyToClipboard(text)
	case "tab":
		m.focusPane = focusCmdBar
		m.docsEnlarged = false
	case "esc":
		m.focusPane = m.lastFocusPane
		m.docsEnlarged = false
	}
	m.layoutViewports()
	return m, nil
}

func (m *mainModel) refreshDocs() {
	m.setDocsContent(m.docsContent())
}

// refreshGlobalDocs rebuilds the modal's docs column for the highlighted
// global flag — same header + full-description layout the main docs pane
// uses for flags in docsContent().
func (m *mainModel) refreshGlobalDocs() {
	f := m.globalFlags[m.globalFlagIdx]
	content := flagNameStyle.Render(flagDocsLabel(f))
	if f.Description != "" {
		content += "\n\n" + f.Description
	}
	m.globalDocs.SetContent(wordWrap(content, m.globalDocs.Width()))
	m.globalDocs.GotoTop()
}

// setDocsContent wraps and applies pre-computed docs text at the viewport's
// current width. Split from refreshDocs so callers that must resize the
// viewport before a focus change (e.g. entering enlarge) can capture
// docsContent() against the old focus and apply it at the new width.
func (m *mainModel) setDocsContent(content string) {
	m.docs.SetYOffset(0)
	width := m.docs.Width()
	if width < 10 {
		width = 78 // fallback before first WindowSizeMsg
	}
	m.docs.SetContent(wordWrap(content, width))
}

// docStyler applies the terminal styling used when rendering docs text. The
// plain styler (identity functions) yields the same content and ordering
// without Lip Gloss escapes, used for clipboard copy.
type docStyler struct {
	plain  bool
	header func(...string) string
	bold   func(...string) string
	flag   func(...string) string
}

var renderedStyler = docStyler{false, headerStyle.Render, boldStyle.Render, flagNameStyle.Render}
var plainStyler = docStyler{true,
	func(strs ...string) string { return strings.Join(strs, "") },
	func(strs ...string) string { return strings.Join(strs, "") },
	func(strs ...string) string { return strings.Join(strs, "") },
}

// docsContent renders the docs pane text with Lip Gloss styling (for display).
func (m mainModel) docsContent() string {
	return m.docsContentStyled(renderedStyler)
}

// docsContentPlain returns the docs text as readable plain text, without
// terminal styling or viewport decorations, for clipboard copy.
func (m mainModel) docsContentPlain() string {
	return m.docsContentStyled(plainStyler)
}

func (m mainModel) docsContentStyled(s docStyler) string {
	cmds := m.currentCommands()
	if len(cmds) == 0 || m.cmdIdx >= len(cmds) {
		if s.plain {
			return "no description"
		}
		return dimItemStyle.Render("no description")
	}
	cmd := cmds[m.cmdIdx]

	switch m.focusPane {
	case focusFlags:
		flags := m.currentFlags()
		if m.flagIdx < len(flags) {
			f := flags[m.flagIdx]
			header := s.flag(flagDocsLabel(f))
			if f.Description == "" {
				return header
			}
			return header + "\n\n" + f.Description
		}
	case focusSubcmds:
		if m.subIdx < len(cmd.SubCmds) {
			sub := cmd.SubCmds[m.subIdx]
			return buildDocsBlockStyled(sub.Name, cmd.Name+" "+sub.Name, sub.Alias, sub.Description, sub.Args, sub.Flags, sub.RequiredUsage, nil, s)
		}
	}
	return buildDocsBlockStyled(cmd.Name, cmd.Name, cmd.Alias, cmd.Description, cmd.Args, cmd.Flags, cmd.RequiredUsage, cmd.SubCmds, s)
}

// flagLongForm returns the canonical long spelling; a ShortOnly flag has only
// its Value.
func flagLongForm(f Flag) string {
	if f.ShortOnly {
		return f.Value
	}
	if strings.HasPrefix(f.Value, "--") {
		return f.Value
	}
	return "--" + f.Name
}

// flagBarForm and flagExecForm both return f.Value — the single execution
// spelling, deterministically. Alternate spellings (Alias, Alternates) are
// documentation-only metadata; they appear in flagDocsLabel, never in the
// built command or the bar.
func flagBarForm(f Flag) string {
	return f.Value
}

func flagExecForm(f Flag) string {
	return f.Value
}

// flagDocsLabel renders a flag as jj --help shows it:
// "-m, --message <MESSAGE>" or "-A, --insert-after <REVSETS> [aliases: --after, -d]".
// Every accepted spelling (Alias and Alternates) is displayed here and only here.
// A ShortOnly flag ("-x" on run) shows just its Value — no "--"+Name is invented.
func flagDocsLabel(f Flag) string {
	label := f.Value
	if !f.ShortOnly && len(f.Value) == 2 && f.Value[0] == '-' && f.Value[1] != '-' {
		label = f.Value + ", --" + f.Name
	}
	if f.InputType != "" {
		label += " <" + f.InputType + ">"
	}
	aliases := make([]string, 0, len(f.Alternates)+1)
	if f.Alias != "" {
		aliases = append(aliases, "--"+f.Alias)
	}
	aliases = append(aliases, f.Alternates...)
	if len(aliases) > 0 {
		label += " [aliases: " + strings.Join(aliases, ", ") + "]"
	}
	return label
}

func buildDocsBlockStyled(name, usagePath, alias, desc string, args []Arg, flags []Flag, requiredUsage string, subCmds []SubCommand, s docStyler) string {
	var b strings.Builder

	// Build usage synopsis: jj <path> [OPTIONS] <required flags> [ARG[...]]
	// jj always shows [OPTIONS] (global options apply to every command), and
	// required-flag/group syntax (e.g. "<--onto|--insert-after|--insert-before>")
	// is sourced verbatim from `jj util markdown-help` by gen-descriptions,
	// since Jutsu's own Mandatory flag doesn't reliably mean "jj requires this".
	var usage strings.Builder
	usage.WriteString("jj ")
	usage.WriteString(usagePath)
	usage.WriteString(" [OPTIONS]")
	if requiredUsage != "" {
		usage.WriteString(" ")
		usage.WriteString(requiredUsage)
	}
	// A command that dispatches to subcommands and has no Args of its own
	// (e.g. config, bookmark, git) always takes a required COMMAND
	// positional in real jj usage. "help" is excluded since it already
	// models this itself via a variadic, optional Args entry.
	if len(subCmds) > 0 && len(args) == 0 {
		usage.WriteString(" <COMMAND>")
	}
	for _, a := range args {
		if a.Required {
			if a.Variadic {
				usage.WriteString(" <")
				usage.WriteString(a.Name)
				usage.WriteString(">...")
			} else {
				usage.WriteString(" <")
				usage.WriteString(a.Name)
				usage.WriteString(">")
			}
		} else {
			if a.Variadic {
				usage.WriteString(" [")
				usage.WriteString(a.Name)
				usage.WriteString("]...")
			} else {
				usage.WriteString(" [")
				usage.WriteString(a.Name)
				usage.WriteString("]")
			}
		}
	}

	// Section order matches `jj --help`: Name → Alias → Description → Usage → Subcommands → Arguments → Options
	b.WriteString(s.header(name))
	if alias != "" {
		b.WriteString("\n\n")
		b.WriteString(s.header("Alias"))
		b.WriteString("\n  ")
		b.WriteString(alias)
	}
	if desc != "" {
		b.WriteString("\n\n")
		b.WriteString(desc)
	}
	b.WriteString("\n\n")
	b.WriteString(s.header("Usage"))
	b.WriteString("\n  ")
	b.WriteString(usage.String())
	if len(subCmds) > 0 {
		b.WriteString("\n\n")
		b.WriteString(s.header("Subcommands"))
		for _, sub := range subCmds {
			line := s.bold(sub.Name)
			if sub.Summary != "" {
				line += " — " + sub.Summary
			}
			b.WriteString("\n  ")
			b.WriteString(line)
		}
	}
	if len(args) > 0 {
		b.WriteString("\n\n")
		b.WriteString(s.header("Arguments"))
		for _, a := range args {
			argLabel := a.Name
			if a.Variadic {
				argLabel += "..."
			}
			b.WriteString("\n  ")
			b.WriteString(s.bold(argLabel))
			if a.Description != "" {
				b.WriteString("\n")
				b.WriteString(indentBlock(a.Description))
			}
		}
	}
	if len(flags) > 0 {
		b.WriteString("\n\n")
		b.WriteString(s.header("Options"))
		for i, f := range flags {
			if i > 0 {
				b.WriteString("\n")
			}
			b.WriteString("\n  ")
			b.WriteString(s.flag(flagDocsLabel(f)))
			if f.Description != "" {
				b.WriteString("\n")
				b.WriteString(indentBlock(f.Description))
			}
		}
	}
	return b.String()
}

// indentMarker flags a prose line for wordWrap to wrap-and-indent under its
// heading. A literal leading space is already claimed by wordWrap's
// preformatted-diagram passthrough below, so a non-printable marker is used
// instead of indenting here directly.
const indentMarker = "\x01"

// indentBlock marks every prose line of a multi-paragraph description so
// each paragraph — not just the first — ends up indented under its flag or
// argument name once wordWrap runs. Blank separator lines and
// already-indented preformatted (diagram) lines pass through untouched.
func indentBlock(s string) string {
	lines := strings.Split(s, "\n")
	for i, line := range lines {
		if line == "" || strings.HasPrefix(line, " ") || strings.HasPrefix(line, "\t") {
			continue
		}
		lines[i] = indentMarker + line
	}
	return strings.Join(lines, "\n")
}

// wordWrap wraps s so no visible line exceeds width characters. It preserves
// existing newlines and handles paragraph breaks (blank lines). Prose lines
// have their whitespace normalized to single spaces — this must apply
// regardless of whether the line needs to wrap, so short and long lines, and
// normal vs. enlarged panes, render identically. Lines starting with
// whitespace are preformatted (fenced diagram/code blocks, emitted indented
// by gen-descriptions): they pass through verbatim, hard-truncated at width
// so they can never wrap and grow a fixed-size box.
func wordWrap(s string, width int) string {
	if width <= 0 {
		return s
	}
	var out strings.Builder
	paragraphs := strings.Split(s, "\n")
	for i, line := range paragraphs {
		if i > 0 {
			out.WriteByte('\n')
		}
		// Already-styled lines (e.g. rendered headers) pass through untouched.
		if strings.HasPrefix(line, "\x1b") {
			out.WriteString(line)
			continue
		}
		// Preformatted lines: verbatim, truncated instead of wrapped.
		if strings.HasPrefix(line, " ") || strings.HasPrefix(line, "\t") {
			if r := []rune(line); len(r) > width {
				line = string(r[:width])
			}
			out.WriteString(line)
			continue
		}
		// Word-wrap at width, collapsing whitespace to single spaces. A
		// marked line (indentBlock) wraps at width-2 and indents every
		// resulting line, so continuation paragraphs line up under the
		// same heading as the first one instead of drifting to column 0.
		indent := ""
		avail := width
		if rest, ok := strings.CutPrefix(line, indentMarker); ok {
			line = rest
			indent = "  "
			if avail = width - 2; avail < 1 {
				avail = 1
			}
		}
		words := strings.Fields(line)
		col := 0
		for wi, w := range words {
			wlen := len([]rune(w))
			if wi == 0 {
				out.WriteString(indent)
				out.WriteString(w)
				col = wlen
			} else if col+1+wlen > avail {
				out.WriteByte('\n')
				out.WriteString(indent)
				out.WriteString(w)
				col = wlen
			} else {
				out.WriteByte(' ')
				out.WriteString(w)
				col += 1 + wlen
			}
		}
	}
	return out.String()
}
