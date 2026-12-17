package core

import (
	"os"
	"strings"
	"testing"
)

func parseExample(t *testing.T) *Config {
	t.Helper()
	data, err := os.ReadFile("../../examples/config.yml")
	if err != nil {
		t.Fatal(err)
	}
	cfg, err := Parse(data)
	if err != nil {
		t.Fatal(err)
	}
	return cfg
}

func TestParseExample(t *testing.T) {
	cfg := parseExample(t)
	if got := names(cfg.Commands); got != "vpn,rdp" {
		t.Fatalf("top-level order = %s, want vpn,rdp", got)
	}
	rdp := cfg.Commands[1]
	if rdp.Parent != cfg.Root() || cfg.Root().Parent != nil {
		t.Fatal("top-level commands should hang off the synthetic root")
	}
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

func TestParseInvalid(t *testing.T) {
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
	for yml, want := range cases {
		_, err := Parse([]byte(yml))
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
