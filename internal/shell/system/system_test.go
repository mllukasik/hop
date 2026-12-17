package system

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/mllukasik/hop/internal/core"
)

func TestConfigPath(t *testing.T) {
	t.Setenv("HOME", "/home/jan")
	t.Setenv("HOP_CONFIG", "")
	if got, _ := ConfigPath(); got != "/home/jan/.hop/config.yml" {
		t.Errorf("default = %q", got)
	}
	t.Setenv("HOP_CONFIG", "/tmp/x.yml")
	if got, _ := ConfigPath(); got != "/tmp/x.yml" {
		t.Errorf("with HOP_CONFIG = %q", got)
	}
}

func write(t *testing.T, name, content string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestLoadConfig(t *testing.T) {
	p := write(t, "config.yml", "commands: {a: {run: x}}")
	cfg, abs, err := LoadConfig(p)
	if err != nil {
		t.Fatal(err)
	}
	if abs != p || len(cfg.Commands) != 1 {
		t.Errorf("abs = %q, commands = %d", abs, len(cfg.Commands))
	}
}

func TestLoadConfigRelativePathBecomesAbsolute(t *testing.T) {
	p := write(t, "config.yml", "commands: {a: {run: x}}")
	t.Chdir(filepath.Dir(p))
	_, abs, err := LoadConfig("config.yml")
	if err != nil || abs != p {
		t.Errorf("abs = %q, err = %v; want %q", abs, err, p)
	}
}

func TestLoadConfigErrors(t *testing.T) {
	_, _, err := LoadConfig("/nope/config.yml")
	if err == nil || !strings.Contains(err.Error(), "config not found: /nope/config.yml") {
		t.Errorf("missing file: %v", err)
	}

	p := write(t, "config.yml", "commands: {a: {scirpt: x}}")
	_, _, err = LoadConfig(p)
	if err == nil || !strings.HasPrefix(err.Error(), p+": ") || !strings.Contains(err.Error(), "scirpt") {
		t.Errorf("parse error should be prefixed with the path: %v", err)
	}
}

func TestOSEnv(t *testing.T) {
	t.Setenv("HOME", "/home/jan")
	t.Setenv("HOP_TEST_MARKER", "1")
	env := OS{ConfigPath: "/cfg/dir/config.yml"}.Env()

	if env.ConfigDir != "/cfg/dir" || env.Home != "/home/jan" || env.Euid != os.Geteuid() {
		t.Errorf("env = %+v", env)
	}
	if !slices.Contains(env.Base, "HOP_TEST_MARKER=1") {
		t.Error("Base should be the current environment")
	}
}

func TestInteractiveNeedsTerminals(t *testing.T) {
	f, err := os.Create(filepath.Join(t.TempDir(), "f"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = f.Close() })
	if interactive(f, f) {
		t.Error("regular files are not a terminal")
	}
	r, w, _ := os.Pipe()
	t.Cleanup(func() { _ = r.Close(); _ = w.Close() })
	if interactive(r, w) {
		t.Error("pipes are not a terminal")
	}
}

func TestExecErrorsBeforeExec(t *testing.T) {
	dir := t.TempDir()
	notExec := filepath.Join(dir, "x.sh")
	if err := os.WriteFile(notExec, []byte("#!/bin/sh\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		inv  core.Invocation
		want string
	}{
		{core.Invocation{Argv: []string{filepath.Join(dir, "missing.sh")}, Script: filepath.Join(dir, "missing.sh")}, "script"},
		{core.Invocation{Argv: []string{notExec}, Script: notExec}, "chmod +x"},
		{core.Invocation{Argv: []string{"hop-no-such-binary-xyz"}}, "hop-no-such-binary-xyz"},
	}
	for _, tc := range cases {
		err := (OS{}).Exec(tc.inv)
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%q: err = %v, want %q", tc.inv.Argv, err, tc.want)
		}
	}
}

// TestExecReplacesProcess re-runs this test binary; the child execs a shell
// command, so the child's output and exit code must be the command's.
func TestExecReplacesProcess(t *testing.T) {
	if os.Getenv("HOP_EXEC_CHILD") == "1" {
		err := (OS{}).Exec(core.Invocation{
			Argv: []string{"/bin/sh", "-c", `echo "got $HOP_X"; exit 7`},
			Env:  []string{"HOP_X=hi"},
		})
		_, _ = os.Stderr.WriteString("exec returned: " + err.Error())
		os.Exit(1)
	}

	cmd := exec.Command(os.Args[0], "-test.run=^TestExecReplacesProcess$")
	cmd.Env = append(os.Environ(), "HOP_EXEC_CHILD=1")
	out, err := cmd.Output()

	var exit *exec.ExitError
	if !errors.As(err, &exit) || exit.ExitCode() != 7 {
		t.Fatalf("exit = %v, want code 7 (stderr: %s)", err, exitStderr(err))
	}
	if got := strings.TrimSpace(string(out)); got != "got hi" {
		t.Errorf("stdout = %q, want %q (env must be exactly inv.Env)", got, "got hi")
	}
}

func exitStderr(err error) string {
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		return string(exit.Stderr)
	}
	return ""
}
