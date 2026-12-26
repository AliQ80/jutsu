package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
)

// errNoSSHHost signals fetchHostKey couldn't resolve an SSH host for the remote
// (non-SSH URL or unreadable remote list) — caller falls back to the terminal.
var errNoSSHHost = errors.New("no ssh host for remote")

type execResultMsg struct {
	inv    jjInvocation
	output string
	err    error
}

type jjCompatibility int

const (
	jjUnknown jjCompatibility = iota
	jjWorks
	jjOlder
	jjNewer
)

func classifyJJVersion(version string) jjCompatibility {
	// Official jj builds can append a commit hash to the installed version.
	version, _, _ = strings.Cut(version, "-")
	major, minor, patch, ok := parseSemver(version)
	if !ok || major < 0 || minor < 0 || patch < 0 {
		return jjUnknown
	}
	wantMajor, wantMinor, _, _ := parseSemver(compatJJVersion)
	switch {
	case major == wantMajor && minor == wantMinor:
		return jjWorks
	case major < wantMajor || (major == wantMajor && minor < wantMinor):
		return jjOlder
	default:
		return jjNewer
	}
}

type jjVersionMsg string

func fetchJJVersion() tea.Cmd {
	return func() tea.Msg {
		out, err := exec.Command("jj", "--version").Output()
		if err != nil {
			return jjVersionMsg("")
		}
		// output is e.g. "jj 0.42.0\n" — take first line only
		line, _, _ := strings.Cut(strings.TrimSpace(string(out)), "\n")
		return jjVersionMsg(line)
	}
}

// latestTagMsg carries the latest tag name resolved from the current jj repo
// (empty if jj is unavailable, the working directory is not a jj repo, or the
// repo has no tags yet). When non-empty and the build-stamped jutsuVersion is
// still "dev", the about modal substitutes this value as the display version.
type latestTagMsg string

// fetchLatestTag resolves the latest tag in the current jj repo at startup,
// so a `go run .` / `go build` from source (where jutsuVersion defaults to
// "dev") shows the real release tag instead of "dev". No-op when jj is
// missing or we're not in a jj repo.
func fetchLatestTag() tea.Cmd {
	return func() tea.Msg {
		// --no-graph suppresses the ◆ / ~ decoration jj log normally prints
		// ahead of the template output, so we get just the tag name(s).
		// The `tags` template emits space-separated names if multiple tags
		// point to the same commit; take the first.
		out, err := exec.Command("jj", "log", "-r", "tags()", "--limit", "1", "--no-graph", "-T", "tags").Output()
		if err != nil {
			return latestTagMsg("")
		}
		line := strings.TrimSpace(string(out))
		if line == "" {
			return latestTagMsg("")
		}
		tag, _, _ := strings.Cut(line, " ")
		return latestTagMsg(tag)
	}
}

type releaseCheckStatus int

const (
	releaseChecking releaseCheckStatus = iota
	releaseCurrent
	releaseNewer
	releaseFailed
	releaseSourceBuild
)

// releaseCheckMsg carries the startup result and, for a newer release, its details.
type releaseCheckMsg struct {
	status  releaseCheckStatus
	version string
	url     string
}

const releaseRepo = "AliQ80/jutsu"

// releaseEndpoint is the GitHub API URL for the latest published release.
// It is a package-level variable (not a const) so unit tests can repoint it at
// an httptest server without touching the network.
var releaseEndpoint = "https://api.github.com/repos/" + releaseRepo + "/releases/latest"

// releaseClient bounds the lookup so an offline or slow network can never make
// startup appear hung. GitHub expects a User-Agent; the bare Go client is
// rejected with 403, so it's set on every request.
var releaseClient = &http.Client{Timeout: 3 * time.Second}

// fetchLatestRelease decodes tag_name + html_url from the GitHub latest-release
// endpoint. Any failure (network error, non-200 status, decode error, or a
// missing tag_name) returns "", "" and a non-nil error — callers treat that as
// "no update" so lookup errors stay silent and never disrupt startup.
func fetchLatestRelease() (tag, url string, err error) {
	req, err := http.NewRequest(http.MethodGet, releaseEndpoint, nil)
	if err != nil {
		return "", "", err
	}
	req.Header.Set("User-Agent", "jutsu/"+jutsuVersion)

	resp, err := releaseClient.Do(req)
	if err != nil {
		return "", "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", "", fmt.Errorf("unexpected status %d", resp.StatusCode)
	}

	var body struct {
		TagName string `json:"tag_name"`
		HTMLURL string `json:"html_url"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		return "", "", err
	}
	if body.TagName == "" {
		return "", "", fmt.Errorf("missing tag_name")
	}
	return body.TagName, body.HTMLURL, nil
}

// parseSemver parses a strict "vMAJOR.MINOR.PATCH" (the leading "v" and a "jj "
// prefix are both optional) into its numeric components. Anything with the
// wrong component count, a prerelease/build suffix (e.g. "1.2.3-rc1"), or
// non-numeric parts fails (ok=false) — so dev, malformed, and prerelease tags
// are ineligible for comparison rather than mis-ordered.
func parseSemver(s string) (major, minor, patch int, ok bool) {
	s = strings.TrimPrefix(s, "jj ")
	s = strings.TrimPrefix(s, "v")
	parts := strings.Split(s, ".")
	if len(parts) != 3 {
		return 0, 0, 0, false
	}
	var nums [3]int
	for i, p := range parts {
		n, err := strconv.Atoi(p)
		if err != nil {
			return 0, 0, 0, false
		}
		nums[i] = n
	}
	return nums[0], nums[1], nums[2], true
}

// isUpdateAvailable reports whether latestTag is a published release strictly
// newer than the running build. The running version must itself parse as a
// strict release version — a "dev" or otherwise unparseable build yields false
// (no notification), matching the "development version without a comparable
// version" ineligibility rule.
func isUpdateAvailable(latestTag string) bool {
	runMaj, runMin, runPatch, runOK := parseSemver(jutsuVersion)
	if !runOK {
		return false
	}
	latMaj, latMin, latPatch, latOK := parseSemver(latestTag)
	if !latOK {
		return false
	}
	if latMaj != runMaj {
		return latMaj > runMaj
	}
	if latMin != runMin {
		return latMin > runMin
	}
	return latPatch > runPatch
}

// checkRelease checks once at startup for release builds.
func checkRelease() tea.Cmd {
	return func() tea.Msg {
		if _, _, _, ok := parseSemver(jutsuVersion); !ok {
			return releaseCheckMsg{status: releaseSourceBuild}
		}
		tag, url, err := fetchLatestRelease()
		if _, _, _, ok := parseSemver(tag); err != nil || !ok {
			return releaseCheckMsg{status: releaseFailed}
		}
		if !isUpdateAvailable(tag) {
			return releaseCheckMsg{status: releaseCurrent}
		}
		return releaseCheckMsg{status: releaseNewer, version: tag, url: url}
	}
}

type copyDoneMsg struct {
	err error
}

// clipboardCmd builds the wl-copy command for text, explicitly publishing it
// as `text/plain;charset=utf-8` so the clipboard owns unambiguous plain text
// rather than relying on wl-copy's default type inference. Exposed for unit
// tests to assert the invocation without a live desktop clipboard.
func clipboardCmd(text string) *exec.Cmd {
	cmd := exec.Command("wl-copy", "-t", "text/plain;charset=utf-8")
	cmd.Stdin = strings.NewReader(text)
	return cmd
}

// clipboardCopy invokes the system clipboard command. It is a package-level
// variable (not a const) so unit tests can substitute a fake without requiring
// a live desktop clipboard (e.g. Wayland). The default runs wl-copy.
var clipboardCopy = func(text string) error {
	return clipboardCmd(text).Run()
}

func copyToClipboard(text string) tea.Cmd {
	return func() tea.Msg {
		return copyDoneMsg{err: clipboardCopy(text)}
	}
}

// execInteractiveResultMsg carries the result of executeInteractive
// (defined per-OS in pty_exec.go / pty_exec_windows.go). On platforms with
// pty support, output holds the plain-text tail recovered after the
// subprocess's alternate screen closed (e.g. jj's post-squash summary);
// it's "" if nothing usable was captured, or always on Windows.
type execInteractiveResultMsg struct {
	inv    jjInvocation
	output string
	err    error
}

// executeCommand runs a composed invocation directly — no shell — so an input
// value containing spaces or shell syntax reaches jj as one literal argument.
// execArgv adds --color=always, since output is captured through a pipe where
// jj would otherwise drop colour.
func executeCommand(inv jjInvocation) tea.Cmd {
	return func() tea.Msg {
		argv := inv.execArgv()
		if len(argv) == 0 {
			return execResultMsg{inv: inv, err: errors.New("no command to run")}
		}
		cmd := exec.Command(argv[0], argv[1:]...)
		// Detach from the controlling terminal so a command that unexpectedly
		// needs a prompt (e.g. jj git push hitting an SSH host-key or
		// credential prompt) fails fast instead of hanging the TUI. The
		// failure is then classified in model.go's execResultMsg handler,
		// which surfaces the host-key / auth modal.
		detachFromTTY(cmd)
		out, err := cmd.CombinedOutput()
		return execResultMsg{
			inv:    inv,
			output: string(out),
			err:    err,
		}
	}
}

// needsNavigationPrompt reports whether jj could not ask which revision to
// target because the initial next or prev run was detached from the terminal.
func needsNavigationPrompt(inv jjInvocation, output string) bool {
	if inv.commandIndex < 1 || inv.commandIndex >= len(inv.argv) {
		return false
	}
	command := inv.argv[inv.commandIndex]
	return (command == "next" || command == "prev") &&
		strings.HasSuffix(strings.TrimSpace(stripANSI(output)), "Error: Cannot prompt for input since the output is not connected to a terminal")
}

// isRemoteGitCommand reports whether inv is a jj network operation that can
// legitimately need a live prompt (SSH host-key approval, HTTPS credentials).
// Only these are worth classifying + surfacing a modal for after a failure.
// Matching adjacent argv elements (rather than substrings of the display text)
// keeps an input value like a commit message containing "git push" out of it.
func isRemoteGitCommand(inv jjInvocation) bool {
	for i, a := range inv.argv {
		if a != "git" || i+1 >= len(inv.argv) {
			continue
		}
		switch inv.argv[i+1] {
		case "push", "fetch", "clone":
			return true
		}
	}
	return false
}

// --- Failure classification -------------------------------------------------
//
// A remote op that failed under the detached (no-tty) run couldn't answer a
// prompt it needed. These predicates read the combined output to decide which
// modal (if any) to surface. Signatures are OpenSSH/git English strings; a
// locale-translated message falls through to a plain error (accepted risk).

// isChangedHostKey is the DANGER case: the remote's key no longer matches the
// one pinned in known_hosts (possible MITM, or a legitimate server rotation).
// Jutsu never offers one-tap trust here — the user must resolve it deliberately.
func isChangedHostKey(out string) bool {
	return strings.Contains(out, "REMOTE HOST IDENTIFICATION HAS CHANGED")
}

// isUnknownHostKey reports the safe first-connect case: the host simply isn't in
// known_hosts yet. This is the one Jutsu handles in-TUI (fingerprint modal).
func isUnknownHostKey(out string) bool {
	if isChangedHostKey(out) {
		return false
	}
	return strings.Contains(out, "Host key verification failed") ||
		strings.Contains(out, "host key is known for") // "No ED25519 host key is known for ..."
}

// isAuthFailure reports a failure the detached (no-tty) run couldn't get past
// but a real terminal might: an HTTPS username/password prompt, or a public-key
// rejection that's really a passphrase-protected key ssh couldn't unlock
// without a tty. These route to the guided-terminal modal. (When the key is
// genuinely unauthorized the terminal retry just fails again — harmless.)
func isAuthFailure(out string) bool {
	for _, sig := range []string{
		"could not read Username",
		"could not read Password",
		"Authentication failed",
		"terminal prompts disabled",
		"fatal: could not read",
		"Permission denied (publickey",
	} {
		if strings.Contains(out, sig) {
			return true
		}
	}
	return false
}

type hostKeyFetchedMsg struct {
	host         string       // host[:port] display label
	fingerprint  string       // human `ssh-keygen -lf` output (one line per key type)
	keyscanLines string       // raw ssh-keyscan output to append to known_hosts
	push         jjInvocation // the original invocation to silently retry after trust
	err          error        // non-nil → couldn't scan; caller falls back to terminal
}

type knownHostAddedMsg struct {
	push jjInvocation
	err  error
}

// remoteHostFor resolves the SSH host[:port] the failed command was pushing to,
// by reading `jj git remote list` and parsing the selected remote's URL. Returns
// ("", "") for non-SSH (https/git) remotes or when resolution fails — the caller
// then falls back to the guided-terminal modal.
func remoteHostFor(inv jjInvocation) (host, port string) {
	out, err := exec.Command("jj", "git", "remote", "list").Output()
	if err != nil {
		return "", ""
	}
	return parseSSHHost(remoteURL(string(out), selectedRemoteName(inv)))
}

// selectedRemoteName extracts the --remote value from the invocation's literal
// args, or "" when unset. Reading argv (not the display string) means a remote
// name containing spaces stays intact.
func selectedRemoteName(inv jjInvocation) string {
	for i, a := range inv.argv {
		if a == "--remote" && i+1 < len(inv.argv) {
			return inv.argv[i+1]
		}
		if v, ok := strings.CutPrefix(a, "--remote="); ok {
			return v
		}
	}
	return ""
}

// remoteURL selects URL from `jj git remote list`, preferring named remote, then origin, then sole remote.
func remoteURL(list, name string) string {
	remotes := map[string]string{}
	var order []string
	for line := range strings.SplitSeq(list, "\n") {
		f := strings.Fields(line)
		if len(f) >= 2 {
			remotes[f[0]] = f[1]
			order = append(order, f[0])
		}
	}
	if name != "" {
		return remotes[name]
	}
	if u, ok := remotes["origin"]; ok {
		return u
	}
	if len(order) == 1 {
		return remotes[order[0]]
	}
	return ""
}

// parseSSHHost parses host and port from SSH remote URL; returns empty for non-SSH schemes.
func parseSSHHost(remote string) (host, port string) {
	remote = strings.TrimSpace(remote)
	if remote == "" {
		return "", ""
	}
	if strings.Contains(remote, "://") {
		u, err := url.Parse(remote)
		if err != nil || u.Scheme != "ssh" {
			return "", "" // https:// or git:// — no host key to approve
		}
		return u.Hostname(), u.Port()
	}
	// scp-like syntax: [user@]host:path (the colon precedes a path, not a port).
	if at := strings.LastIndex(remote, "@"); at >= 0 {
		remote = remote[at+1:]
	}
	if host, _, ok := strings.Cut(remote, ":"); ok {
		return host, ""
	}
	return remote, ""
}

// fetchHostKey scans SSH host keys and fingerprints; on failure returns error to fallback to terminal modal. Runs off the Update loop.
func fetchHostKey(push jjInvocation) tea.Cmd {
	return func() tea.Msg {
		fail := func(err error) tea.Msg {
			return hostKeyFetchedMsg{push: push, err: err}
		}
		host, port := remoteHostFor(push)
		if host == "" {
			return fail(errNoSSHHost)
		}
		args := []string{}
		if port != "" && port != "22" {
			args = append(args, "-p", port)
		}
		args = append(args, host)
		scan, err := exec.Command("ssh-keyscan", args...).Output()
		if err != nil {
			return fail(err)
		}
		if len(bytes.TrimSpace(scan)) == 0 {
			return fail(os.ErrNotExist) // host unreachable / no keys returned
		}
		fpCmd := exec.Command("ssh-keygen", "-lf", "-")
		fpCmd.Stdin = bytes.NewReader(scan)
		fp, err := fpCmd.Output()
		if err != nil {
			return fail(err)
		}
		return hostKeyFetchedMsg{
			host:         host,
			fingerprint:  strings.TrimRight(string(fp), "\n"),
			keyscanLines: string(scan),
			push:         push,
		}
	}
}

// addKnownHost appends scanned keys to ~/.ssh/known_hosts (0600) and signals retry.
func addKnownHost(keyscanLines string, push jjInvocation) tea.Cmd {
	return func() tea.Msg {
		home, err := os.UserHomeDir()
		if err != nil {
			return knownHostAddedMsg{push: push, err: err}
		}
		path := filepath.Join(home, ".ssh", "known_hosts")
		if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			return knownHostAddedMsg{push: push, err: err}
		}
		f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0600)
		if err != nil {
			return knownHostAddedMsg{push: push, err: err}
		}
		defer f.Close()
		data := keyscanLines
		if !strings.HasSuffix(data, "\n") {
			data += "\n"
		}
		_, err = f.WriteString(data)
		return knownHostAddedMsg{push: push, err: err}
	}
}
