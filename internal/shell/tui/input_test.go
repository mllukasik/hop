package tui

import (
	"errors"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
)

func value(t *testing.T, m tea.Model) (string, error) {
	t.Helper()
	return m.(*input).result()
}

func TestInputTypeAndEnter(t *testing.T) {
	var m tea.Model = newInput("user", false)
	m = typeText(m, "jan")
	m, cmd := typeKeys(m, "enter")
	if !isQuit(cmd) {
		t.Fatal("enter should quit")
	}
	if v, err := value(t, m); v != "jan" || err != nil {
		t.Errorf("got %q, %v", v, err)
	}
}

func TestInputBackspace(t *testing.T) {
	var m tea.Model = newInput("user", false)
	m = typeText(m, "jann")
	m, _ = typeKeys(m, "backspace", "enter")
	if v, _ := value(t, m); v != "jan" {
		t.Errorf("got %q", v)
	}
}

func TestInputRequiresValue(t *testing.T) {
	m, cmd := typeKeys(newInput("user", false), "enter")
	if isQuit(cmd) {
		t.Fatal("empty enter must not quit")
	}
	if !strings.Contains(plain(m), "value required") {
		t.Errorf("view:\n%s", plain(m))
	}
	m = typeText(m, "x")
	if strings.Contains(plain(m), "value required") {
		t.Error("hint should disappear after typing")
	}
}

func TestInputBackAndCancel(t *testing.T) {
	for k, want := range map[string]error{"esc": ErrBack, "ctrl+c": ErrCancelled} {
		m, cmd := typeKeys(newInput("user", false), k)
		if !isQuit(cmd) {
			t.Errorf("%s should quit", k)
		}
		if _, err := value(t, m); !errors.Is(err, want) {
			t.Errorf("%s: err = %v, want %v", k, err, want)
		}
	}
}

func TestInputVimKeysAreText(t *testing.T) {
	var m tea.Model = newInput("user", false)
	m = typeText(m, "jkqh/")
	m, cmd := typeKeys(m, "enter")
	if v, _ := value(t, m); !isQuit(cmd) || v != "jkqh/" {
		t.Errorf("got %q", v)
	}
}

func TestSecretIsMasked(t *testing.T) {
	var m tea.Model = newInput("password", true)
	m = typeText(m, "s3cr3t")

	v := plain(m)
	if strings.Contains(v, "s3cr3t") {
		t.Fatalf("secret visible while typing:\n%s", v)
	}
	if !strings.Contains(v, "password: ******") {
		t.Errorf("want one * per char:\n%s", v)
	}

	m, _ = typeKeys(m, "enter")
	if got, _ := value(t, m); got != "s3cr3t" {
		t.Errorf("value = %q", got)
	}
	if v := strings.TrimSpace(plain(m)); v != "✓ password: ******" {
		t.Errorf("summary = %q", v)
	}
}

func TestInputSummary(t *testing.T) {
	m := typeText(newInput("user", false), "jan")
	m, _ = typeKeys(m, "enter")
	if v := strings.TrimSpace(plain(m)); v != "✓ user: jan" {
		t.Errorf("summary = %q", v)
	}
	m, _ = typeKeys(newInput("user", false), "esc")
	if v := strings.TrimSpace(plain(m)); v != "" {
		t.Errorf("view after esc = %q", v)
	}
}
