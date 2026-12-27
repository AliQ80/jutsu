package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

// withJutsuVersion temporarily overrides the package-level jutsuVersion
// (restored after the test) so individual cases can simulate both dev
// builds and ldflag-stamped release builds without leaking across tests.
func withJutsuVersion(t *testing.T, v string) {
	t.Helper()
	saved := jutsuVersion
	jutsuVersion = v
	t.Cleanup(func() { jutsuVersion = saved })
}

// second esc is a no-op after modal closed.
func TestAboutModalOpensAndClosesWithEsc(t *testing.T) {
	m := newModel()
	m.width, m.height = 120, 40
	m.focusPane = focusCategories

	qMsg := tea.KeyPressMsg{Code: '?', Text: "?"}
	updated, _ := m.Update(qMsg)
	m = updated.(mainModel)
	if !m.aboutModalOpen {
		t.Fatal(`"?" from a composer pane did not open the about modal`)
	}

	escMsg := tea.KeyPressMsg{Code: tea.KeyEscape}
	updated, _ = m.Update(escMsg)
	m = updated.(mainModel)
	if m.aboutModalOpen {
		t.Fatal("esc did not close the about modal")
	}

	// Second esc is a no-op (modal already closed, focus still on a composer pane).
	updated, _ = m.Update(escMsg)
	m = updated.(mainModel)
	if m.focusPane != focusCategories {
		t.Errorf("a stray esc moved focus: want focusCategories, got %d", m.focusPane)
	}
}

// '?' is a literal character in inputs pane, so modal must not open.
func TestAboutModalDoesNotOpenInInputsPane(t *testing.T) {
	m := newModel()
	m.width, m.height = 120, 40
	m.focusPane = focusInputs

	qMsg := tea.KeyPressMsg{Code: '?', Text: "?"}
	updated, _ := m.Update(qMsg)
	m = updated.(mainModel)
	if m.aboutModalOpen {
		t.Fatal(`"?" opened the about modal while focusPane == focusInputs; should be a literal character`)
	}
}

// respects modal mutex: about modal stays closed when global-options modal open.
func TestAboutModalDoesNotOpenWhileGlobalOptionsModalOpen(t *testing.T) {
	m := newModel()
	m.width, m.height = 120, 40
	m.focusPane = focusCategories
	m.freezeBackdrop()
	m.globalFlagsModalOpen = true

	qMsg := tea.KeyPressMsg{Code: '?', Text: "?"}
	updated, _ := m.Update(qMsg)
	m = updated.(mainModel)
	if m.aboutModalOpen {
		t.Error(`"?" opened the about modal while the global-options modal was open`)
	}
	if !m.globalFlagsModalOpen {
		t.Error(`global-options modal closed unexpectedly when "?" was pressed`)
	}
}

// q's app-wide semantics are quit, not close; cmd must be quit signal.
func TestQInsideAboutModalQuits(t *testing.T) {
	m := newModel()
	m.width, m.height = 120, 40
	m.aboutModalOpen = true

	qMsg := tea.KeyPressMsg{Code: 'q', Text: "q"}
	_, cmd := m.Update(qMsg)
	if cmd == nil {
		t.Fatal(`"q" inside the about modal returned nil cmd; expected tea.Quit`)
	}
	// Bubble Tea encodes Quit as a typed nil; the conventional check is that
	// the cmd exists (nil cmd == swallowed key). We don't compare the typed
	// nil directly because the underlying message type is unexported.
}

// guards against static content regression (e.g., renaming jutsuVersion).
func TestRenderAboutModalContainsVersionAndLink(t *testing.T) {
	m := newModel()
	got := m.renderAboutModal()
	if !strings.Contains(got, "Jutsu") {
		t.Errorf("renderAboutModal() missing %q substring; got:\n%s", "Jutsu", got)
	}
	if !strings.Contains(got, jutsuVersion) {
		t.Errorf("renderAboutModal() missing %q substring; got:\n%s", jutsuVersion, got)
	}
	// The docs URL must appear as one unbroken substring — a wrap or clip
	// would split it across lines and fail this contains check.
	if !strings.Contains(got, "https://aliq80.github.io/jutsu/") {
		t.Errorf("renderAboutModal() missing docs URL; got:\n%s", got)
	}
	if strings.Contains(got, "github.com/AliQ80/jutsu") {
		t.Errorf("renderAboutModal() still shows the repository link; got:\n%s", got)
	}
	// The footer was removed — esc-only-close is documented in
	// handleAboutModalKeys; surfacing it inside the modal was redundant.
	if strings.Contains(got, "close") {
		t.Errorf("renderAboutModal() should not include an esc-close footer; got:\n%s", got)
	}
}

func TestRenderAboutModalTitleCentered(t *testing.T) {
	m := newModel()
	m.width, m.height = 80, 24
	m.cwdPath = strings.Repeat("a", 60)
	got := stripANSI(m.renderAboutModal())
	if !strings.Contains(got, "folder    "+m.cwdPath) || lipgloss.Width(got) > m.width {
		t.Fatalf("About at 80 columns does not fit the complete folder: %q", got)
	}
	for _, line := range strings.Split(got, "\n") {
		if strings.Trim(strings.TrimSpace(line), "│┃ ") != "Jutsu" {
			continue
		}
		left, right, _ := strings.Cut(line, "Jutsu")
		if difference := lipgloss.Width(left) - lipgloss.Width(right); difference < -1 || difference > 1 {
			t.Errorf("About title is not centered: %q", line)
		}
		if lipgloss.Width(line) != lipgloss.Width(got) {
			t.Errorf("About title line does not span the modal: %q", line)
		}
		return
	}
	t.Fatalf("About title is missing: %q", got)
}

func TestAboutDisplayVersion(t *testing.T) {
	for _, tc := range []struct{ stamp, tag, want string }{
		{"0.11.0", "", "v0.11.0"},
		{"v0.11.0", "0.5.0", "v0.11.0"},
		{"vv0.11.0", "", "v0.11.0"},
		{"0.12.0-rc1", "", "v0.12.0-rc1"},
		{"0.12.0+build", "", "v0.12.0+build"},
		{"dev", "0.5.0", "v0.5.0"},
		{"dev", "", "dev"},
		{"nightly", "", "nightly"},
	} {
		t.Run(tc.stamp+"/"+tc.tag, func(t *testing.T) {
			withJutsuVersion(t, tc.stamp)
			m := newModel()
			m.latestTag = tc.tag
			if got := m.displayVersion(); got != tc.want || jutsuVersion != tc.stamp {
				t.Errorf("display version = %q, want %q; build stamp = %q", got, tc.want, jutsuVersion)
			}
		})
	}
}

// proves runtime fallback tag appears in modal output.
func TestRenderAboutModalUsesRuntimeFallback(t *testing.T) {
	withJutsuVersion(t, "dev")
	m := newModel()
	m.width, m.height = 120, 40
	m.latestTag = "0.5.0"

	got := stripANSI(m.renderAboutModal())
	if !strings.Contains(got, "jutsu     v0.5.0") {
		t.Errorf("renderAboutModal() missing %q; runtime fallback did not reach render; got:\n%s",
			"jutsu     v0.5.0", got)
	}
	if strings.Contains(got, "jutsu     dev") {
		t.Errorf("renderAboutModal() still shows %q after fallback; got:\n%s", "jutsu     dev", got)
	}
}

func TestAboutVersionStatusTextAndColor(t *testing.T) {
	withJutsuVersion(t, "v1.2.3")
	m := newModel()
	m.width, m.height = 80, 24
	const green = "\x1b[38;2;166;227;161m"
	const peach = "\x1b[38;2;250;179;135m"
	const grey = "\x1b[38;2;186;194;222m"
	const red = "\x1b[38;2;243;139;168m"
	checkRow := func(label, want, color string) {
		t.Helper()
		for _, line := range strings.Split(m.renderAboutModal(), "\n") {
			row := strings.Trim(strings.TrimSpace(stripANSI(line)), "│ ")
			if !strings.HasPrefix(row, label+" ") {
				continue
			}
			if !strings.HasSuffix(row, want) || !strings.Contains(line, color+want) ||
				strings.Count(row, "✓") != strings.Count(want, "✓") {
				t.Errorf("%s row should show %q in %q, got %q", label, want, color, line)
			}
			return
		}
		t.Errorf("missing %s row", label)
	}

	for status, want := range map[releaseCheckStatus]struct{ text, color string }{
		releaseChecking:    {"checking for updates…", grey},
		releaseCurrent:     {"✓", green},
		releaseNewer:       {"update available", peach},
		releaseFailed:      {"could not check for updates", grey},
		releaseSourceBuild: {"source build, not checked", grey},
	} {
		m.releaseStatus = status
		checkRow("jutsu", want.text, want.color)
	}
	const buildCode = "-7d3823140123456789abcdef0123456789abcdef"
	for version, want := range map[string]struct{ number, status, color string }{
		"jj 0.47.0":             {"v0.47.0", "✓", green},
		"jj 0.47.0" + buildCode: {"v0.47.0", "✓", green},
		"jj 0.45.0" + buildCode: {"v0.45.0", "▲ older than the supported v0.47.1", red},
		"jj 0.47.1" + buildCode: {"v0.47.1", "✓", green},
		"jj 0.46.0":             {"v0.46.0", "▲ older than the supported v0.47.1", red},
		"jj 0.48.0":             {"v0.48.0", "▲ newer than the supported v0.47.1", red},
		"jj 0.47.1":             {"v0.47.1", "✓", green},
		"jj 0.45.0":             {"v0.45.0", "▲ older than the supported v0.47.1", red},
		"":                      {"", "version not found (supported: v0.47.1)", grey},
		"unreadable":            {"", "version not found (supported: v0.47.1)", grey},
	} {
		m.jjVersion = version
		checkRow("jj", want.status, want.color)
		if want.number != "" && !strings.Contains(stripANSI(m.renderAboutModal()), "jj        "+want.number) {
			t.Errorf("missing jj version %q", want.number)
		}
	}
}

func TestAboutUpdateActionsAtMinimumSize(t *testing.T) {
	m := newModel()
	m.width, m.height = 80, 24
	m.cwdPath = strings.Repeat("a", 60)
	m.releaseStatus = releaseNewer
	m.latestReleaseVersion = "v1.2.4"
	m.latestReleaseURL = "https://github.com/AliQ80/jutsu/releases/tag/v1.2.4"
	if got := stripANSI(m.renderAboutModal()); !strings.Contains(got, "u  Update and restart") || lipgloss.Height(got) > m.height {
		t.Fatalf("update action is not visible at 80x24: %q", got)
	}
	m.updater = &updateAttempt{}
	m.updateStatus = "Downloading…"
	m.updateDownload = &updateDownloadProgress{1 << 20, 2 << 20}
	for _, height := range []int{24, 18} {
		m.height = height
		got := stripANSI(m.renderAboutModal())
		for _, want := range []string{"Updating…", "50%", "esc cancel and close", "q cancel and quit"} {
			if !strings.Contains(got, want) {
				t.Errorf("active update lacks %q at 80x%d: %q", want, height, got)
			}
		}
		if lipgloss.Height(got) > height || lipgloss.Width(got) > m.width {
			t.Errorf("active update modal exceeds 80x%d", height)
		}
		lines := strings.Split(got, "\n")
		blanks := 0
		for _, line := range lines[2 : len(lines)-2] {
			if strings.Trim(line, "│ ") == "" {
				blanks++
			}
		}
		if height == 24 && blanks != 5 || height == 18 && blanks != 0 {
			t.Errorf("active update at 80x%d has %d blank content rows", height, blanks)
		}
	}
}

func TestAboutFolderPath(t *testing.T) {
	root := filepath.VolumeName(t.TempDir()) + string(filepath.Separator)
	home := filepath.Join(root, "home", "sam")
	inside := filepath.Join(home, "work", "app")
	outside := filepath.Join(root, "srv", "work", "app")
	sibling := filepath.Join(root, "home", "samuel", "app")
	for _, tc := range []struct{ name, path, home, want string }{
		{"home", home, home, "~"},
		{"inside", inside, home, filepath.Join("~", "work", "app")},
		{"outside", outside, home, outside},
		{"sibling", sibling, home, sibling},
		{"no home", inside, "", inside},
		{"root home", inside, root, inside},
		{"unreadable folder", "?", home, "?"},
		{"terminal controls", inside + "\n\x1b", home, filepath.Join("~", "work", "app") + "  "},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := aboutFolderPath(tc.path, tc.home); got != tc.want {
				t.Errorf("display path = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestWorkingFolderInAboutAndHelp(t *testing.T) {
	t.Chdir(t.TempDir())
	path, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	m := newModel()
	home, _ := os.UserHomeDir()
	wantPath := aboutFolderPath(path, home)
	m.width, m.height = max(120, lipgloss.Width(wantPath)+18), 40
	about := stripANSI(m.renderAboutModal())
	help := stripANSI(m.renderHelpBar(m.width))
	if !strings.Contains(about, "folder    "+wantPath) {
		t.Errorf("About does not show the working path: %q", about)
	}
	if !strings.Contains(help, "📂 "+filepath.Base(path)) || strings.Contains(help, path) {
		t.Errorf("help bar does not show just the folder name: %q", help)
	}
}

func TestAboutPathFitsTerminal(t *testing.T) {
	sep := string(filepath.Separator)
	for _, tc := range []struct{ name, path, want string }{
		{"62 cells", "~" + sep + strings.Repeat("a", 56) + sep + "app", "~" + sep + strings.Repeat("a", 56) + sep + "app"},
		{"63 cells", "~" + sep + strings.Repeat("a", 57) + sep + "app", "…" + sep + "app"},
		{"keeps whole folders", "~" + sep + strings.Repeat("a", 60) + sep + "work" + sep + "app", "…" + sep + "work" + sep + "app"},
		{"long name", strings.Repeat("a", 65) + "app", "…" + strings.Repeat("a", 58) + "app"},
		{"wide characters", strings.Repeat("界", 32), "…" + strings.Repeat("界", 30)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := newModel()
			m.width, m.height = 80, 24
			m.cwdPath = tc.path
			got := stripANSI(m.renderAboutModal())
			if !strings.Contains(got, "folder    "+tc.want+" ") || lipgloss.Width(got) > m.width {
				t.Errorf("expected path %q in modal within 80 columns: %q", tc.want, got)
			}
		})
	}
}

func TestAboutAlignsVersionStatuses(t *testing.T) {
	withJutsuVersion(t, "v0.9.0")
	m := newModel()
	m.width, m.height = 80, 24
	m.releaseStatus = releaseCurrent
	m.jjVersion = "jj 0.47.1"
	frame := stripANSI(m.renderAboutModal())
	if !strings.Contains(frame, "jutsu     v0.9.0   ✓") ||
		!strings.Contains(frame, "jj        v0.47.1  ✓") {
		t.Errorf("check marks should line up: %q", frame)
	}
}

func TestAboutRowGroupsAndLabelColor(t *testing.T) {
	withJutsuVersion(t, "0.11.0")
	m := newModel()
	m.width, m.height = 80, 24
	m.cwdPath = filepath.Join("~", "work")
	m.jjVersion = "jj 0.47.1"
	m.releaseStatus = releaseCurrent
	frame := m.renderAboutModal()
	lines := strings.Split(stripANSI(frame), "\n")
	var rows []string
	for _, line := range lines[2 : len(lines)-2] {
		rows = append(rows, strings.Trim(line, "│ "))
	}
	want := []string{
		"Jutsu", "",
		"folder    " + m.cwdPath, "",
		"jutsu     v0.11.0  ✓", "jj        v0.47.1  ✓", "",
		"docs      https://aliq80.github.io/jutsu/",
	}
	if !slices.Equal(rows, want) {
		t.Errorf("About rows = %q, want %q", rows, want)
	}
	for _, label := range []string{"folder", "jutsu", "jj", "docs"} {
		if !strings.Contains(frame, "\x1b[38;2;137;180;250m"+label+"\x1b[") {
			t.Errorf("%q label is missing its blue foreground", label)
		}
	}
	if !strings.Contains(frame, headerStyle.Render("Jutsu")) {
		t.Error("About title is missing its header style")
	}
}

func TestAboutKeepsWarningAndDocsWhenPaddingWouldClip(t *testing.T) {
	withJutsuVersion(t, "dev")
	for _, tc := range []struct {
		name  string
		width int
		tag   string
		want  string
	}{
		{"long source tag", 80, "v2.0.0-release-candidate.1+build.20261227", "▲ older than the supported v0.47.1"},
		{"narrow warning", 60, "", "▲ older than the supported v0.47.1"},
		{"narrow docs", 46, "", "https://aliq80.github.io/jutsu/"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := newModel()
			m.width, m.height = tc.width, 24
			m.latestTag = tc.tag
			m.releaseStatus = releaseSourceBuild
			m.jjVersion = "jj 0.46.0"
			frame := stripANSI(m.renderAboutModal())
			if !strings.Contains(frame, tc.want) || lipgloss.Width(frame) > m.width {
				t.Errorf("About should fit %q at width %d: %s", tc.want, m.width, frame)
			}
		})
	}
}
