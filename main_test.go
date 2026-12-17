package main

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// End-to-end: build the real binary and run it like a user would
// (without a terminal, so no TUI).

var hopBin string

func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "hop-e2e")
	if err != nil {
		panic(err)
	}
	hopBin = filepath.Join(dir, "hop")
	if out, err := exec.Command("go", "build", "-o", hopBin, ".").CombinedOutput(); err != nil {
		panic("build failed: " + string(out))
	}
	code := m.Run()
	_ = os.RemoveAll(dir)
	os.Exit(code)
}

type e2e struct {
	stdout, stderr string
	code           int
}

func hop(t *testing.T, config string, args ...string) e2e {
	t.Helper()
	cmd := exec.Command(hopBin, args...)
	cmd.Env = append(os.Environ(), "HOP_CONFIG="+config)
	var out, errb strings.Builder
	cmd.Stdout, cmd.Stderr = &out, &errb
	err := cmd.Run()
	code := 0
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		code = exit.ExitCode()
	} else if err != nil {
		t.Fatal(err)
	}
	return e2e{out.String(), errb.String(), code}
}

func setup(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	cfg := `
commands:
  rdp:
    description: Remote desktop
    sub:
      evie:
        script: scripts/show.sh
        params:
          - name: host
            type: choice
            options: [app01, app02]
          - name: domain
            default: EVIE
      fail:
        run: exit 3
`
	script := "#!/bin/sh\necho \"host=$HOP_HOST domain=$HOP_DOMAIN\"\n"
	must(t, os.MkdirAll(filepath.Join(dir, "scripts"), 0o755))
	must(t, os.WriteFile(filepath.Join(dir, "config.yml"), []byte(cfg), 0o644))
	must(t, os.WriteFile(filepath.Join(dir, "scripts", "show.sh"), []byte(script), 0o755))
	return filepath.Join(dir, "config.yml")
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func TestE2ERunsScriptWithParams(t *testing.T) {
	r := hop(t, setup(t), "rdp", "evie", "--host", "app02")
	if r.code != 0 {
		t.Fatalf("code = %d, stderr = %s", r.code, r.stderr)
	}
	if r.stdout != "host=app02 domain=EVIE\n" {
		t.Errorf("stdout = %q", r.stdout)
	}
	if r.stderr != "using defaults: domain=EVIE\n" {
		t.Errorf("stderr = %q (no styling expected when not a terminal)", r.stderr)
	}
}

func TestE2EExitCodeComesFromCommand(t *testing.T) {
	if r := hop(t, setup(t), "rdp", "fail"); r.code != 3 {
		t.Errorf("code = %d, want 3", r.code)
	}
}

func TestE2EMissingParamWithoutTerminal(t *testing.T) {
	r := hop(t, setup(t), "rdp", "evie")
	if r.code != 1 || r.stderr != "hop: rdp/evie: missing --host (no terminal to ask)\n" {
		t.Errorf("code = %d, stderr = %q", r.code, r.stderr)
	}
}

func TestE2EConfigErrors(t *testing.T) {
	r := hop(t, "/nope/config.yml")
	if r.code != 1 || !strings.Contains(r.stderr, "config not found: /nope/config.yml") {
		t.Errorf("code = %d, stderr = %q", r.code, r.stderr)
	}

	bad := filepath.Join(t.TempDir(), "config.yml")
	must(t, os.WriteFile(bad, []byte("commands:\n  a:\n    scirpt: x\n"), 0o644))
	r = hop(t, bad)
	if r.code != 1 || !strings.Contains(r.stderr, `line 3: unknown key "scirpt"`) {
		t.Errorf("code = %d, stderr = %q", r.code, r.stderr)
	}
}

func TestE2EHelp(t *testing.T) {
	r := hop(t, setup(t), "--help")
	if r.code != 0 || !strings.Contains(r.stdout, "Handy Operations Picker") || !strings.Contains(r.stdout, "rdp") {
		t.Errorf("code = %d, stdout = %s", r.code, r.stdout)
	}
}

func TestE2EVersionAndHelpWorkWithoutConfig(t *testing.T) {
	for _, args := range [][]string{{"--version"}, {"--help"}} {
		r := hop(t, "/nope/config.yml", args...)
		if r.code != 0 || r.stdout == "" {
			t.Errorf("%v: code = %d, stdout = %q, stderr = %q", args, r.code, r.stdout, r.stderr)
		}
	}
	r := hop(t, "/nope/config.yml", "rdp")
	if r.code != 1 || !strings.Contains(r.stderr, "config not found") {
		t.Errorf("rdp without config: code = %d, stderr = %q", r.code, r.stderr)
	}
}
