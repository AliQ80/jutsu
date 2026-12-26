package main

import (
	"slices"
	"strings"
	"testing"
)

func TestFileSearchBinaryOptions(t *testing.T) {
	for _, detail := range []string{"--name-only", "-n"} {
		t.Run(detail, func(t *testing.T) {
			m := newModel()
			focusCommand(t, &m, "file", "search")
			selectFlag(t, &m, "-p", "needle")
			selectFlag(t, &m, detail, "")
			for _, option := range []string{"--skip-binary", "--binary-as-text", "--skip-binary"} {
				flags := m.currentFlags()
				index := slices.IndexFunc(flags, func(f Flag) bool { return f.Value == option })
				if index < 0 {
					t.Fatalf("file search is missing %s", option)
				}
				toggleFlagAt(flags, index, m.inputs)
				want := []string{"jj", "file", "search", "-p", "needle", detail, option}
				if got := m.buildInvocation().argv; !slices.Equal(got, want) {
					t.Errorf("argv = %q, want %q", got, want)
				}
			}
		})
	}
}

func TestJJ047CorrectedCatalogInvocations(t *testing.T) {
	for _, tc := range []struct {
		command, sub, arg, input string
	}{
		{"operation", "integrate", "OPERATION", "abc"},
		{"workspace", "rename", "NEW_WORKSPACE_NAME", "other"},
	} {
		t.Run(tc.sub, func(t *testing.T) {
			m := newModel()
			focusCommand(t, &m, tc.command, tc.sub)
			if !m.hasIncompleteInputs() {
				t.Fatal("empty positional input did not block execution")
			}
			setArg(&m, tc.arg, tc.input)
			want := []string{"jj", tc.command, tc.sub, tc.input}
			if got := m.buildInvocation().argv; m.hasIncompleteInputs() || !slices.Equal(got, want) {
				t.Errorf("argv = %q, want a complete %q", got, want)
			}
		})
	}

	m := newModel()
	focusCommand(t, &m, "operation", "revert")
	selectFlag(t, &m, "--what", "repo")
	if got, want := m.buildInvocation().argv, []string{"jj", "operation", "revert", "--what", "repo"}; !slices.Equal(got, want) {
		t.Errorf("argv = %q, want %q", got, want)
	}

	focusCommand(t, &m, "bookmark", "move")
	for _, tc := range []struct{ value, input, label string }{
		{"-f", "@-", "-f, --from <REVSETS>"},
		{"-t", "@", "-t, --to <REVSET>"},
	} {
		selectFlag(t, &m, tc.value, tc.input)
		if got := flagDocsLabel(*findFlag(m.currentFlags(), tc.value)); got != tc.label {
			t.Errorf("label = %q, want %q", got, tc.label)
		}
	}
	if got, want := m.buildInvocation().argv, []string{"jj", "bookmark", "move", "-f", "@-", "-t", "@"}; !slices.Equal(got, want) {
		t.Errorf("argv = %q, want %q", got, want)
	}
}

func TestUtilDiffOutputOptions(t *testing.T) {
	m := newModel()
	focusCommand(t, &m, "diff", "")
	diffFlags := m.currentFlags()
	focusCommand(t, &m, "util", "diff")
	setArg(&m, "PATH1", "left")
	setArg(&m, "PATH2", "right")
	flags := m.currentFlags()
	for _, option := range []string{"-s", "--stat", "--types", "--name-only"} {
		index := slices.IndexFunc(flags, func(f Flag) bool { return f.Value == option })
		if index < 0 {
			t.Fatalf("util diff is missing %s", option)
		}
		reference := findFlag(diffFlags, option)
		if flags[index].Description != reference.Description || flagDocsLabel(flags[index]) != flagDocsLabel(*reference) {
			t.Errorf("util diff %s help differs from jj diff", option)
		}
		toggleFlagAt(flags, index, m.inputs)
		want := []string{"jj", "util", "diff", "left", "right", option}
		if got := m.buildInvocation().argv; !slices.Equal(got, want) {
			t.Errorf("argv = %q, want %q", got, want)
		}
	}
}

func TestJJ047UpdatedHelp(t *testing.T) {
	m := newModel()
	focusCommand(t, &m, "resolve", "")
	resolve := m.currentCommands()[m.cmdIdx]
	if !strings.Contains(resolve.Description, "Conflicts with any number of sides are supported") || !strings.Contains(resolve.Description, "`:editor`") {
		t.Errorf("resolve help = %q", resolve.Description)
	}
	tool := findFlag(m.currentFlags(), "--tool")
	if tool == nil || !strings.Contains(tool.Description, "`:editor` opens the conflict markers in your text editor") {
		t.Errorf("resolve --tool help lacks the built-in editor: %+v", tool)
	}
	focusCommand(t, &m, "config", "gc")
	gc := m.currentCommands()[m.cmdIdx].SubCmds[m.subIdx]
	if !strings.Contains(gc.Description, "repo and workspace config directories whose paths no longer exist") {
		t.Errorf("config gc help = %q", gc.Description)
	}
}

func TestJJ047ConvergeAndBookmarkDeleteLabels(t *testing.T) {
	m := newModel()
	focusCommand(t, &m, "converge", "")
	selectFlag(t, &m, "-r", "@")
	if got := flagDocsLabel(*findFlag(m.currentFlags(), "-r")); got != "-r, --revision <REVSETS>" {
		t.Errorf("converge label = %q, want -r, --revision <REVSETS>", got)
	}
	if got, want := m.buildInvocation().argv, []string{"jj", "converge", "-r", "@"}; !slices.Equal(got, want) {
		t.Errorf("argv = %q, want %q", got, want)
	}

	focusCommand(t, &m, "bookmark", "delete")
	m.focusPane = 2
	if docs := stripANSI(m.docsContent()); !strings.Contains(docs, "Alias\n  d\n") {
		t.Errorf("bookmark delete help lacks alias d: %q", docs)
	}
}
