package core

import "testing"

func TestNodePath(t *testing.T) {
	root := &Node{}
	rdp := &Node{Name: "rdp", Parent: root}
	evie := &Node{Name: "evie", Parent: rdp}

	cases := map[*Node]string{root: "", rdp: "rdp", evie: "rdp/evie"}
	for n, want := range cases {
		if got := n.Path(); got != want {
			t.Errorf("Path() = %q, want %q", got, want)
		}
	}
}

func TestNodeIsGroup(t *testing.T) {
	if (&Node{Run: "x"}).IsGroup() {
		t.Error("leaf with run reported as group")
	}
	if !(&Node{Sub: Nodes{{Name: "a"}}}).IsGroup() {
		t.Error("node with sub not reported as group")
	}
}

func TestParamEnvName(t *testing.T) {
	cases := map[string]string{
		"user":    "HOP_USER",
		"my-host": "HOP_MY_HOST",
		"a_b":     "HOP_A_B",
	}
	for name, want := range cases {
		if got := (Param{Name: name}).EnvName(); got != want {
			t.Errorf("EnvName(%q) = %q, want %q", name, got, want)
		}
	}
}
