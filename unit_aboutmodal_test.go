package main

import (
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
	m.cwd = strings.Repeat("a", 60)
	got := stripANSI(m.renderAboutModal())
	if !strings.Contains(got, "folder    "+m.cwd) || lipgloss.Width(got) > m.width {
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

// release stamp wins over runtime tag, ensuring user sees most specific version.
func TestRuntimeFallbackOverridesDev(t *testing.T) {
	t.Run("dev + tag resolves to the tag", func(t *testing.T) {
		withJutsuVersion(t, "dev")
		m := newModel()
		m.latestTag = "0.5.0"
		if got := m.displayVersion(); got != "0.5.0" {
			t.Errorf("displayVersion() = %q, want %q", got, "0.5.0")
		}
	})

	t.Run("dev + empty tag stays dev", func(t *testing.T) {
		withJutsuVersion(t, "dev")
		m := newModel()
		m.latestTag = ""
		if got := m.displayVersion(); got != "dev" {
			t.Errorf("displayVersion() = %q, want %q", got, "dev")
		}
	})

	t.Run("release stamp wins over runtime tag", func(t *testing.T) {
		withJutsuVersion(t, "v1.2.3")
		m := newModel()
		m.latestTag = "0.5.0"
		if got := m.displayVersion(); got != "v1.2.3" {
			t.Errorf("displayVersion() = %q, want %q (release stamp must win)", got, "v1.2.3")
		}
	})

	t.Run("release stamp with no runtime tag still resolves to the stamp", func(t *testing.T) {
		withJutsuVersion(t, "v1.2.3")
		m := newModel()
		m.latestTag = ""
		if got := m.displayVersion(); got != "v1.2.3" {
			t.Errorf("displayVersion() = %q, want %q", got, "v1.2.3")
		}
	})
}

// proves runtime fallback tag appears in modal output.
func TestRenderAboutModalUsesRuntimeFallback(t *testing.T) {
	withJutsuVersion(t, "dev")
	m := newModel()
	m.width, m.height = 120, 40
	m.latestTag = "0.5.0"

	got := m.renderAboutModal()
	if !strings.Contains(got, "jutsu     0.5.0") {
		t.Errorf("renderAboutModal() missing %q; runtime fallback did not reach render; got:\n%s",
			"jutsu     0.5.0", got)
	}
	if strings.Contains(got, "jutsu     dev") {
		t.Errorf("renderAboutModal() still shows %q after fallback; got:\n%s", "jutsu     dev", got)
	}
}

func TestAboutVersionStatusText(t *testing.T) {
	withJutsuVersion(t, "v1.2.3")
	m := newModel()
	m.width, m.height = 80, 24
	for status, want := range map[releaseCheckStatus]string{
		releaseChecking:    "checking for updates…",
		releaseCurrent:     "up to date",
		releaseNewer:       "update available",
		releaseFailed:      "could not check for updates",
		releaseSourceBuild: "source build, not checked",
	} {
		m.releaseStatus = status
		if got := stripANSI(m.renderAboutModal()); !strings.Contains(got, "jutsu     v1.2.3  "+want) {
			t.Errorf("About missing Jutsu status %q: %q", want, got)
		}
	}
	const buildCode = "-7d3823140123456789abcdef0123456789abcdef"
	for version, want := range map[string]string{
		"jj 0.47.0":             "v0.47.0  works with Jutsu",
		"jj 0.47.0" + buildCode: "v0.47.0  works with Jutsu",
		"jj 0.45.0" + buildCode: "v0.45.0  older than the supported v0.47.1",
		"jj 0.47.1" + buildCode: "v0.47.1  works with Jutsu",
		"jj 0.46.0":             "v0.46.0  older than the supported v0.47.1",
		"jj 0.48.0":             "v0.48.0  newer than the supported v0.47.1",
		"jj 0.47.1":             "v0.47.1  works with Jutsu",
		"jj 0.45.0":             "v0.45.0  older than the supported v0.47.1",
		"":                      "version not found (supported: v0.47.1)",
		"unreadable":            "version not found (supported: v0.47.1)",
	} {
		m.jjVersion = version
		if got := stripANSI(m.renderAboutModal()); !strings.Contains(got, "jj        "+want) {
			t.Errorf("About missing jj status %q: %q", want, got)
		}
	}
}

func TestAboutUpdateActionsAtMinimumSize(t *testing.T) {
	m := newModel()
	m.width, m.height = 80, 24
	m.cwd = strings.Repeat("a", 60)
	m.releaseStatus = releaseNewer
	m.latestReleaseVersion = "v1.2.4"
	m.latestReleaseURL = "https://github.com/AliQ80/jutsu/releases/tag/v1.2.4"
	if got := stripANSI(m.renderAboutModal()); !strings.Contains(got, "u  Update and restart") || lipgloss.Height(got) > m.height {
		t.Fatalf("update action is not visible at 80x24: %q", got)
	}
	m.updater = &updateAttempt{}
	m.updateStatus = "Downloading…"
	m.updateDownload = &updateDownloadProgress{1 << 20, 2 << 20}
	got := stripANSI(m.renderAboutModal())
	for _, want := range []string{"Updating…", "50%", "esc cancel and close", "q cancel and quit"} {
		if !strings.Contains(got, want) {
			t.Errorf("active update lacks %q at 80x24: %q", want, got)
		}
	}
	if lipgloss.Height(got) > m.height || lipgloss.Width(got) > m.width {
		t.Error("active update modal exceeds 80x24")
	}
}
