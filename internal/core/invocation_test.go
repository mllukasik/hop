package core

import (
	"reflect"
	"slices"
	"testing"
)

var testEnv = Env{ConfigDir: "/cfg", Home: "/home/jan", Euid: 1000, Base: []string{"PATH=/bin"}}

func TestBuildArgv(t *testing.T) {
	params := []Param{{Name: "user"}, {Name: "my-pass"}}
	values := map[string]string{"user": "jan", "my-pass": "s3cr3t"}

	cases := []struct {
		name   string
		node   Node
		euid   int
		argv   []string
		script string
	}{
		{"inline run", Node{Run: "echo hi", Params: params}, 1000,
			[]string{"/bin/sh", "-c", "echo hi"}, ""},
		{"script relative to config dir", Node{Script: "scripts/rdp.sh"}, 1000,
			[]string{"/cfg/scripts/rdp.sh"}, "/cfg/scripts/rdp.sh"},
		{"script in home", Node{Script: "~/bin/x.sh"}, 1000,
			[]string{"/home/jan/bin/x.sh"}, "/home/jan/bin/x.sh"},
		{"absolute script", Node{Script: "/opt/x.sh"}, 1000,
			[]string{"/opt/x.sh"}, "/opt/x.sh"},
		{"root wraps in sudo and keeps only hop params", Node{Run: "vpn", Root: true, Params: params}, 1000,
			[]string{"sudo", "--preserve-env=HOP_USER,HOP_MY_PASS", "--", "/bin/sh", "-c", "vpn"}, ""},
		{"root script", Node{Script: "x.sh", Root: true}, 1000,
			[]string{"sudo", "--", "/cfg/x.sh"}, "/cfg/x.sh"},
		{"root without params", Node{Run: "id", Root: true}, 1000,
			[]string{"sudo", "--", "/bin/sh", "-c", "id"}, ""},
		{"already root: no sudo", Node{Run: "id", Root: true}, 0,
			[]string{"/bin/sh", "-c", "id"}, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			env := testEnv
			env.Euid = tc.euid
			inv := Build(&tc.node, values, env)
			if !reflect.DeepEqual(inv.Argv, tc.argv) {
				t.Errorf("Argv = %q\n          want %q", inv.Argv, tc.argv)
			}
			if inv.Script != tc.script {
				t.Errorf("Script = %q, want %q", inv.Script, tc.script)
			}
		})
	}
}

func TestBuildEnv(t *testing.T) {
	base := []string{"PATH=/bin"}
	n := &Node{Run: "x", Params: []Param{{Name: "user"}, {Name: "password"}}}
	env := testEnv
	env.Base = base

	inv := Build(n, map[string]string{"user": "jan", "password": "p"}, env)

	want := []string{"PATH=/bin", "HOP_USER=jan", "HOP_PASSWORD=p"}
	if !reflect.DeepEqual(inv.Env, want) {
		t.Errorf("Env = %q, want %q", inv.Env, want)
	}
	if len(base) != 1 || cap(base) != 1 {
		t.Error("Build must not touch the caller's base env")
	}
}

func TestBuildNeverPutsValuesInArgv(t *testing.T) {
	n := &Node{Run: "x", Root: true, Params: []Param{{Name: "password", Type: TypeSecret}}}
	inv := Build(n, map[string]string{"password": "s3cr3t"}, testEnv)
	for _, a := range inv.Argv {
		if a == "s3cr3t" || slices.Contains([]string{"HOP_PASSWORD=s3cr3t"}, a) {
			t.Fatalf("secret leaked into argv: %q", inv.Argv)
		}
	}
}
