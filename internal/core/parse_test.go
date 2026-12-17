package core

import (
	"strings"
	"testing"
)

const sample = `
commands:
  vpn:
    description: VPN connections
    sub:
      leo:
        description: Leo VPN
        root: true
        run: openconnect vpn.leo.example.com
        params:
          - name: user
            default: jan
          - name: password
            type: secret
  rdp:
    description: Remote desktop
    sub:
      evie:
        script: scripts/rdp.sh
        params:
          - name: host
            type: choice
            options: [app01, app02]
          - name: port
            default: 3389
      ada:
        script: scripts/rdp.sh
`

func mustParse(t *testing.T, yml string) *Config {
	t.Helper()
	cfg, err := Parse([]byte(yml))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	return cfg
}

func names(ns Nodes) string {
	var s []string
	for _, n := range ns {
		s = append(s, n.Name)
	}
	return strings.Join(s, ",")
}

func TestParseKeepsOrder(t *testing.T) {
	cfg := mustParse(t, sample)
	if got := names(cfg.Commands); got != "vpn,rdp" {
		t.Errorf("top level = %s, want vpn,rdp", got)
	}
	if got := names(cfg.Commands[1].Sub); got != "evie,ada" {
		t.Errorf("rdp sub = %s, want evie,ada", got)
	}
}

func TestParseLinksParents(t *testing.T) {
	cfg := mustParse(t, sample)
	root := cfg.Root()
	if root == nil || root.Name != "" || root.Parent != nil {
		t.Fatalf("Root() = %+v, want unnamed node without parent", root)
	}
	if names(root.Sub) != "vpn,rdp" {
		t.Errorf("root.Sub = %s", names(root.Sub))
	}
	rdp := cfg.Commands[1]
	if rdp.Parent != root {
		t.Error("top-level command should hang off Root()")
	}
	if evie := rdp.Sub[0]; evie.Parent != rdp || evie.Path() != "rdp/evie" {
		t.Errorf("evie parent/path wrong: %q", evie.Path())
	}
}

func TestParseFields(t *testing.T) {
	cfg := mustParse(t, sample)
	leo := cfg.Commands[0].Sub[0]
	if leo.Description != "Leo VPN" || !leo.Root || leo.Run != "openconnect vpn.leo.example.com" {
		t.Errorf("leo = %+v", leo)
	}
	if len(leo.Params) != 2 {
		t.Fatalf("leo params = %d", len(leo.Params))
	}
	if p := leo.Params[0]; p.Name != "user" || p.Default == nil || *p.Default != "jan" {
		t.Errorf("user param = %+v", p)
	}
	if p := leo.Params[1]; p.Type != TypeSecret || p.Default != nil {
		t.Errorf("password param = %+v", p)
	}

	evie := cfg.Commands[1].Sub[0]
	if evie.Script != "scripts/rdp.sh" {
		t.Errorf("script = %q", evie.Script)
	}
	if p := evie.Params[0]; p.Type != TypeChoice || strings.Join(p.Options, ",") != "app01,app02" {
		t.Errorf("host param = %+v", p)
	}
	if p := evie.Params[1]; p.Default == nil || *p.Default != "3389" {
		t.Errorf("numeric default should parse as string: %+v", p)
	}
}

func TestParseRejectsUnknownKeys(t *testing.T) {
	cases := map[string]string{
		"commands:\n  a:\n    scirpt: x\n":                                               `line 3: unknown key "scirpt"`,
		"commands:\n  a:\n    run: x\n    params:\n      - name: e\n        typ: text\n": `line 6: unknown key "typ"`,
		"comands:\n  a:\n    run: x\n":                                                   `line 1: unknown key "comands"`,
	}
	for yml, want := range cases {
		_, err := Parse([]byte(yml))
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%q\n  err = %v, want it to contain %q", yml, err, want)
		}
	}
}

func TestParseRejectsBadShapes(t *testing.T) {
	for _, yml := range []string{
		"commands: [a, b]",
		"commands:\n  a: just a string",
		"commands:\n  a:\n    run: x\n    params: [oops]",
		"commands: {a: {run: [unclosed",
	} {
		if _, err := Parse([]byte(yml)); err == nil {
			t.Errorf("%q: expected an error", yml)
		}
	}
}
