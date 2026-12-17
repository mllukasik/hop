package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadExample(t *testing.T) {
	cfg, err := Load("../../examples/config.yml")
	if err != nil {
		t.Fatal(err)
	}
	if got := names(cfg.Commands); got != "vpn,rdp" {
		t.Fatalf("top-level order = %s, want vpn,rdp", got)
	}
	rdp := cfg.Commands[1]
	if got := names(rdp.Sub); got != "leo,evie,ada" {
		t.Fatalf("rdp order = %s", got)
	}
	evie := rdp.Sub[1]
	if evie.Path() != "rdp/evie" || evie.Parent != rdp {
		t.Fatalf("bad path/parent: %s", evie.Path())
	}
	if p := evie.Params[0]; p.Type != TypeChoice || len(p.Options) != 2 {
		t.Fatalf("host param = %+v", p)
	}
	if p := evie.Params[1]; p.Type != TypeText || p.Default != nil {
		t.Fatalf("user param should default to type text without default: %+v", p)
	}
	if !cfg.Commands[0].Sub[0].Root {
		t.Fatal("vpn/leo should be root")
	}
}

func TestEnvName(t *testing.T) {
	if got := (Param{Name: "my-host"}).EnvName(); got != "HOP_MY_HOST" {
		t.Fatal(got)
	}
}

func TestInvalid(t *testing.T) {
	cases := map[string]string{
		`commands: {a: {scirpt: x}}`:                                                           "unknown key",
		`commands: {a: {description: x}}`:                                                      "exactly one of",
		`commands: {a: {run: x, script: y}}`:                                                   "exactly one of",
		`commands: {a: {root: true, sub: {b: {run: x}}}}`:                                      "leaf commands",
		`commands: {a: {run: x, params: [{name: e, type: choice}]}}`:                           "needs options",
		`commands: {a: {run: x, params: [{name: e, type: nope}]}}`:                             "unknown type",
		`commands: {a: {run: x, params: [{name: e}, {name: e}]}}`:                              "duplicate param",
		`commands: {a: {run: x, params: [{name: quiet}]}}`:                                     "reserved",
		`commands: {a: {run: x, params: [{name: e, options: [x]}]}}`:                           "only allowed for type choice",
		`commands: {a: {run: x, params: [{name: e, type: choice, options: [x], default: y}]}}`: "not one of the options",
		`commands: {}`: "no commands",
	}
	dir := t.TempDir()
	for yml, want := range cases {
		path := filepath.Join(dir, "config.yml")
		if err := os.WriteFile(path, []byte(yml), 0o644); err != nil {
			t.Fatal(err)
		}
		_, err := Load(path)
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s\n  got err %v, want %q", yml, err, want)
		}
	}
}

func names(ns Nodes) string {
	var s []string
	for _, n := range ns {
		s = append(s, n.Name)
	}
	return strings.Join(s, ",")
}
