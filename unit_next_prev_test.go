package main

import (
	"errors"
	"strings"
	"testing"

	"charm.land/bubbles/v2/textinput"
)

func TestNavigationPromptHandoff(t *testing.T) {
	prompt := "Error: Cannot prompt for input since the output is not connected to a terminal"
	failed := errors.New("exit status 1")
	for _, tc := range []struct {
		name, command, repository, output string
		err                               error
		retry                             bool
	}{
		{"next", "next", "", prompt, failed, true},
		{"prev", "prev", "", prompt, failed, true},
		{"next with global option", "next", "path with spaces", prompt, failed, true},
		{"prev with global option", "prev", "path with spaces", prompt, failed, true},
		{"success", "next", "", prompt, nil, false},
		{"different failure", "prev", "", "Error: No ancestor found", failed, false},
		{"different command", "log", "", prompt, failed, false},
		{"command word in global value", "log", "next", prompt, failed, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := newModel()
			focusCommand(t, &m, tc.command, "")
			if tc.repository != "" {
				for i := range m.globalFlags {
					if m.globalFlags[i].Value == "-R" {
						m.globalFlags[i].Selected = true
					}
				}
				input := textinput.New()
				input.SetValue(tc.repository)
				m.inputs["repository"] = input
			}
			inv := m.buildInvocation()
			m.running = true
			updated, cmd := m.Update(execResultMsg{inv: inv, output: tc.output, err: tc.err})
			got := updated.(mainModel)
			if (cmd != nil) != tc.retry || got.running != tc.retry {
				t.Fatalf("handoff pending = %v, running = %v, want %v", cmd != nil, got.running, tc.retry)
			}
			if tc.retry {
				updated, cmd = got.Update(execInteractiveResultMsg{inv: inv, output: prompt, err: failed})
				got = updated.(mainModel)
				if cmd != nil || got.running {
					t.Fatal("failed handoff started another retry")
				}
			}
			if !strings.Contains(strings.Join(got.outputLines, "\n"), tc.output) {
				t.Error("finished command did not show its output")
			}
		})
	}
}
