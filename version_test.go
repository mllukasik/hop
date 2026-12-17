package main

import (
	"runtime/debug"
	"strings"
	"testing"
)

func TestBuildVersion(t *testing.T) {
	info := func(v string) *debug.BuildInfo {
		return &debug.BuildInfo{Main: debug.Module{Version: v}}
	}
	cases := []struct {
		name    string
		ldflags string
		info    *debug.BuildInfo
		want    string
	}{
		{"set by goreleaser", "0.3.0", info("v9.9.9"), "0.3.0"},
		{"go install @version", "", info("v0.2.1"), "0.2.1"},
		{"local build", "", info("(devel)"), "dev"},
		{"no build info", "", nil, "dev"},
	}
	for _, tc := range cases {
		if got := buildVersion(tc.ldflags, tc.info); got != tc.want {
			t.Errorf("%s: got %q, want %q", tc.name, got, tc.want)
		}
	}
}

func TestE2EVersion(t *testing.T) {
	r := hop(t, setup(t), "--version")
	if r.code != 0 || !strings.HasPrefix(r.stdout, "hop version ") {
		t.Errorf("code = %d, stdout = %q", r.code, r.stdout)
	}
}
