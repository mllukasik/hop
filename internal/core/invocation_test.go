package core

import (
	"reflect"
	"testing"
)

func TestBuild(t *testing.T) {
	params := []Param{{Name: "user"}, {Name: "my-pass"}}
	values := map[string]string{"user": "jan", "my-pass": "s3cr3t"}
	env := Env{ConfigDir: "/cfg", Home: "/home/jan", Euid: 1000, Base: []string{"PATH=/bin"}}

	cases := []struct {
		name   string
		node   Node
		euid   int
		argv   []string
		script string
	}{
		{
			name: "inline run",
			node: Node{Run: "echo hi", Params: params},
			argv: []string{"/bin/sh", "-c", "echo hi"},
		},
		{
			name:   "relative script",
			node:   Node{Script: "scripts/rdp.sh", Params: params},
			argv:   []string{"/cfg/scripts/rdp.sh"},
			script: "/cfg/scripts/rdp.sh",
		},
		{
			name:   "home script",
			node:   Node{Script: "~/bin/x.sh"},
			argv:   []string{"/home/jan/bin/x.sh"},
			script: "/home/jan/bin/x.sh",
		},
		{
			name:   "absolute script",
			node:   Node{Script: "/opt/x.sh"},
			argv:   []string{"/opt/x.sh"},
			script: "/opt/x.sh",
		},
		{
			name: "root via sudo keeps only hop params",
			node: Node{Run: "openfortivpn", Root: true, Params: params},
			argv: []string{"sudo", "--preserve-env=HOP_USER,HOP_MY_PASS", "--", "/bin/sh", "-c", "openfortivpn"},
		},
		{
			name: "root without params",
			node: Node{Run: "id", Root: true},
			argv: []string{"sudo", "--", "/bin/sh", "-c", "id"},
		},
		{
			name: "root when already root: no sudo",
			node: Node{Run: "id", Root: true},
			euid: -1, // replaced by 0 below
			argv: []string{"/bin/sh", "-c", "id"},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			e := env
			if tc.euid == -1 {
				e.Euid = 0
			}
			inv := Build(&tc.node, values, e)
			if !reflect.DeepEqual(inv.Argv, tc.argv) {
				t.Errorf("argv = %q, want %q", inv.Argv, tc.argv)
			}
			if inv.Script != tc.script {
				t.Errorf("script = %q, want %q", inv.Script, tc.script)
			}
		})
	}
}

func TestBuildEnv(t *testing.T) {
	base := []string{"PATH=/bin"}
	n := &Node{Run: "x", Params: []Param{{Name: "user"}, {Name: "password"}}}
	inv := Build(n, map[string]string{"user": "jan", "password": "p"}, Env{Base: base})

	want := []string{"PATH=/bin", "HOP_USER=jan", "HOP_PASSWORD=p"}
	if !reflect.DeepEqual(inv.Env, want) {
		t.Errorf("env = %q", inv.Env)
	}
	if len(base) != 1 {
		t.Error("Build must not modify the caller's base env")
	}
	for _, a := range inv.Argv {
		if a == "p" {
			t.Error("secret leaked into argv")
		}
	}
}
