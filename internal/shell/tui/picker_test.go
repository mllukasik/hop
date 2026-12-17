package tui

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
)

func items(names ...string) []Item {
	its := make([]Item, len(names))
	for i, n := range names {
		its[i] = Item{Name: n}
	}
	return its
}

func chosen(t *testing.T, m any) (int, error) {
	t.Helper()
	return m.(*picker).result()
}

func TestPickerEnterChoosesFirst(t *testing.T) {
	m, cmd := typeKeys(newPicker("hop", items("vpn", "rdp")), "enter")
	if !isQuit(cmd) {
		t.Fatal("enter should quit")
	}
	if i, err := chosen(t, m); i != 0 || err != nil {
		t.Errorf("got %d, %v; want 0, nil", i, err)
	}
}

func TestPickerVimMovement(t *testing.T) {
	cases := []struct {
		keys []string
		want int
	}{
		{[]string{"j"}, 1},
		{[]string{"j", "j"}, 2},
		{[]string{"j", "j", "j", "j"}, 2}, // clamps at the bottom
		{[]string{"k"}, 0},                // clamps at the top
		{[]string{"j", "k"}, 0},
		{[]string{"down", "down", "up"}, 1},
		{[]string{"G"}, 2},
		{[]string{"G", "g"}, 0},
	}
	for _, tc := range cases {
		m, _ := typeKeys(newPicker("hop", items("a", "b", "c")), append(tc.keys, "enter")...)
		if i, _ := chosen(t, m); i != tc.want {
			t.Errorf("%v: chose %d, want %d", tc.keys, i, tc.want)
		}
	}
}

func TestPickerLChoosesToo(t *testing.T) {
	m, cmd := typeKeys(newPicker("hop", items("a", "b")), "j", "l")
	if i, _ := chosen(t, m); !isQuit(cmd) || i != 1 {
		t.Errorf("l should choose like enter, got %d", i)
	}
}

func TestPickerBackAndCancel(t *testing.T) {
	cases := map[string]error{"esc": ErrBack, "h": ErrBack, "q": ErrCancelled, "ctrl+c": ErrCancelled}
	for k, want := range cases {
		m, cmd := typeKeys(newPicker("hop", items("a")), k)
		if !isQuit(cmd) {
			t.Errorf("%s should quit", k)
		}
		if _, err := chosen(t, m); !errors.Is(err, want) {
			t.Errorf("%s: err = %v, want %v", k, err, want)
		}
	}
}

func TestPickerFilter(t *testing.T) {
	its := []Item{
		{Name: "leo", Description: "AnyConnect"},
		{Name: "evie", Description: "FortiGate"},
		{Name: "ada", Description: "FortiGate"},
	}

	// filter matches name or description, case-insensitive, keeps original index
	m := typeText(newPicker("hop", its), "/forti")
	m, cmd := typeKeys(m, "j", "enter") // j goes into the filter: "fortij" matches nothing
	if isQuit(cmd) || !strings.Contains(plain(m), "/fortij") {
		t.Fatalf("j should be typed into the filter, not move:\n%s", plain(m))
	}

	m = typeText(newPicker("hop", its), "/forti")
	m, _ = typeKeys(m, "down", "enter")
	if i, _ := chosen(t, m); i != 2 {
		t.Errorf("chose %d, want 2 (ada)", i)
	}

	m = typeText(newPicker("hop", its), "/LEO")
	m, _ = typeKeys(m, "enter")
	if i, _ := chosen(t, m); i != 0 {
		t.Errorf("case-insensitive: chose %d, want 0", i)
	}
}

func TestPickerFilterTypesQInsteadOfQuitting(t *testing.T) {
	m, cmd := typeKeys(newPicker("hop", items("aq", "b")), "/", "q")
	if isQuit(cmd) {
		t.Fatal("q while filtering must not quit")
	}
	if !strings.Contains(plain(m), "/q") {
		t.Errorf("filter text not shown:\n%s", plain(m))
	}
}

func TestPickerFilterEditing(t *testing.T) {
	m := typeText(newPicker("hop", items("leo", "evie")), "/ev")
	m, _ = typeKeys(m, "backspace", "backspace") // filter empty again
	m, _ = typeKeys(m, "backspace")              // leaves filter mode
	m, _ = typeKeys(m, "j", "enter")             // j moves again
	if i, _ := chosen(t, m); i != 1 {
		t.Errorf("chose %d, want 1", i)
	}

	m = typeText(newPicker("hop", items("leo", "evie")), "/ev")
	m, cmd := typeKeys(m, "esc") // clears the filter, does not go back
	if isQuit(cmd) {
		t.Fatal("esc while filtering should only clear the filter")
	}
	m, _ = typeKeys(m, "enter")
	if i, _ := chosen(t, m); i != 0 {
		t.Errorf("after clearing: chose %d, want 0", i)
	}
}

func TestPickerNoMatches(t *testing.T) {
	m := typeText(newPicker("hop", items("a")), "/zzz")
	m, cmd := typeKeys(m, "enter")
	if isQuit(cmd) {
		t.Error("enter with no matches should do nothing")
	}
	if !strings.Contains(plain(m), "no matches") {
		t.Errorf("view:\n%s", plain(m))
	}
}

func TestPickerView(t *testing.T) {
	its := []Item{
		{Name: "vpn", Description: "VPN connections", Group: true},
		{Name: "leo", Description: "Leo VPN", Badge: "root"},
	}
	v := plain(newPicker("hop › vpn", its))
	for _, want := range []string{"hop › vpn", "› vpn", "VPN connections", "Leo VPN", "[root]", "j/k"} {
		if !strings.Contains(v, want) {
			t.Errorf("view misses %q:\n%s", want, v)
		}
	}
}

func TestPickerScrollsLongLists(t *testing.T) {
	var names []string
	for i := range 15 {
		names = append(names, fmt.Sprintf("item%02d", i))
	}
	var m tea.Model = newPicker("hop", items(names...))
	if v := plain(m); strings.Contains(v, "item10") || !strings.Contains(v, "item09") {
		t.Errorf("should show the first 10 items:\n%s", v)
	}
	for range 12 {
		m, _ = typeKeys(m, "j")
	}
	v := plain(m)
	if !strings.Contains(v, "item12") || strings.Contains(v, "item00") {
		t.Errorf("should scroll to item12:\n%s", v)
	}
	if !strings.Contains(v, "13/15") {
		t.Errorf("should show position:\n%s", v)
	}
}

func TestPickerLeavesSummaryLine(t *testing.T) {
	m, _ := typeKeys(newPicker("hop › rdp", items("leo", "evie")), "j", "enter")
	if v := strings.TrimSpace(plain(m)); v != "✓ hop › rdp evie" {
		t.Errorf("done view = %q", v)
	}
	m, _ = typeKeys(newPicker("hop", items("a")), "q")
	if v := strings.TrimSpace(plain(m)); v != "" {
		t.Errorf("cancelled view should be empty, got %q", v)
	}
}
