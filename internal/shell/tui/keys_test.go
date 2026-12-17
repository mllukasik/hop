package tui

import (
	"regexp"
	"testing"

	tea "charm.land/bubbletea/v2"
)

// helpers shared by the TUI tests

func key(s string) tea.KeyPressMsg {
	switch s {
	case "enter":
		return tea.KeyPressMsg{Code: tea.KeyEnter}
	case "esc":
		return tea.KeyPressMsg{Code: tea.KeyEscape}
	case "backspace":
		return tea.KeyPressMsg{Code: tea.KeyBackspace}
	case "down":
		return tea.KeyPressMsg{Code: tea.KeyDown}
	case "up":
		return tea.KeyPressMsg{Code: tea.KeyUp}
	case "ctrl+c":
		return tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl}
	}
	r := []rune(s)[0]
	return tea.KeyPressMsg{Code: r, Text: s}
}

// typeKeys sends every key and returns the last command.
func typeKeys(m tea.Model, keys ...string) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	for _, k := range keys {
		m, cmd = m.Update(key(k))
	}
	return m, cmd
}

// typeText sends each rune of s as a key press.
func typeText(m tea.Model, s string) tea.Model {
	for _, r := range s {
		m, _ = m.Update(key(string(r)))
	}
	return m
}

func isQuit(cmd tea.Cmd) bool {
	if cmd == nil {
		return false
	}
	_, ok := cmd().(tea.QuitMsg)
	return ok
}

var ansiRe = regexp.MustCompile(`\x1b\[[0-9;:?<>=]*[a-zA-Z]`)

func plain(m tea.Model) string {
	return ansiRe.ReplaceAllString(m.View().Content, "")
}

func TestKeyHelpers(t *testing.T) {
	for _, s := range []string{"enter", "esc", "backspace", "down", "up", "ctrl+c", "j", "/", "G"} {
		if got := key(s).String(); got != s {
			t.Errorf("key(%q).String() = %q", s, got)
		}
	}
}
