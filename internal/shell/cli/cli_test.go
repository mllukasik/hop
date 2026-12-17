package cli

import (
	"bytes"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/mllukasik/hop/internal/core"
	"github.com/mllukasik/hop/internal/shell/tui"
)

const testConfig = `
commands:
  vpn:
    description: VPN connections
    sub:
      leo:
        description: Leo VPN
        root: true
        run: openconnect leo
        params:
          - name: user
            default: jan
          - name: password
            type: secret
  rdp:
    description: Remote desktop
    sub:
      evie:
        description: Evie app servers
        script: scripts/rdp.sh
        params:
          - name: host
            type: choice
            options: [app01, app02]
          - name: user
          - name: domain
            default: EVIE
      ada:
        description: Ada server
        run: xfreerdp ada
`

// --- fakes ---

type fakeSystem struct {
	interactive bool
	execErr     error
	executed    []core.Invocation
}

func (f *fakeSystem) Interactive() bool { return f.interactive }
func (f *fakeSystem) Env() core.Env {
	return core.Env{ConfigDir: "/cfg", Home: "/home/jan", Euid: 1000, Base: []string{"PATH=/bin"}}
}
func (f *fakeSystem) Exec(inv core.Invocation) error {
	f.executed = append(f.executed, inv)
	return f.execErr
}

// step is one scripted answer from the user.
type step struct {
	pick  int
	input string
	err   error
}

type call struct {
	kind   string // "pick" or "input"
	title  string // picker title or input label
	items  []tui.Item
	secret bool
}

type fakePrompter struct {
	t     *testing.T
	steps []step
	calls []call
}

func (f *fakePrompter) next() step {
	f.t.Helper()
	if len(f.steps) == 0 {
		f.t.Fatalf("unexpected prompt, calls so far: %+v", f.calls)
	}
	s := f.steps[0]
	f.steps = f.steps[1:]
	return s
}

func (f *fakePrompter) Pick(title string, items []tui.Item) (int, error) {
	f.calls = append(f.calls, call{kind: "pick", title: title, items: items})
	s := f.next()
	return s.pick, s.err
}

func (f *fakePrompter) Input(label string, secret bool) (string, error) {
	f.calls = append(f.calls, call{kind: "input", title: label, secret: secret})
	s := f.next()
	return s.input, s.err
}

// --- harness ---

type result struct {
	code     int
	stdout   string
	stderr   string
	sys      *fakeSystem
	prompter *fakePrompter
}

func (r result) exec(t *testing.T) core.Invocation {
	t.Helper()
	if len(r.sys.executed) != 1 {
		t.Fatalf("executed %d times, want 1 (stderr: %s)", len(r.sys.executed), r.stderr)
	}
	return r.sys.executed[0]
}

func (r result) titles() []string {
	var ts []string
	for _, c := range r.prompter.calls {
		ts = append(ts, c.kind+":"+c.title)
	}
	return ts
}

func run(t *testing.T, interactive bool, steps []step, args ...string) result {
	t.Helper()
	cfg, err := core.Parse([]byte(testConfig))
	if err != nil {
		t.Fatal(err)
	}
	sys := &fakeSystem{interactive: interactive}
	p := &fakePrompter{t: t, steps: steps}
	var out, errb bytes.Buffer
	app := &App{
		Config:     cfg,
		ConfigPath: "/cfg/config.yml",
		System:     sys,
		Prompter:   p,
		Stdout:     &out,
		Stderr:     &errb,
	}
	code := app.Run(args)
	if len(p.steps) > 0 {
		t.Errorf("%d scripted answers left unused", len(p.steps))
	}
	return result{code, out.String(), errb.String(), sys, p}
}

func envHas(t *testing.T, inv core.Invocation, kvs ...string) {
	t.Helper()
	for _, kv := range kvs {
		if !slices.Contains(inv.Env, kv) {
			t.Errorf("env misses %s: %q", kv, inv.Env)
		}
	}
}

// --- direct invocation ---

func TestRunWithAllFlags(t *testing.T) {
	r := run(t, false, nil, "rdp", "evie", "--host", "app02", "--user", "ola")
	if r.code != 0 {
		t.Fatalf("code = %d, stderr = %s", r.code, r.stderr)
	}
	inv := r.exec(t)
	if !slices.Equal(inv.Argv, []string{"/cfg/scripts/rdp.sh"}) {
		t.Errorf("argv = %q", inv.Argv)
	}
	envHas(t, inv, "HOP_HOST=app02", "HOP_USER=ola", "HOP_DOMAIN=EVIE", "PATH=/bin")
	if !strings.Contains(r.stderr, "using defaults: domain=EVIE") {
		t.Errorf("stderr = %q", r.stderr)
	}
}

func TestQuietHidesDefaultsNote(t *testing.T) {
	for _, q := range []string{"-q", "--quiet"} {
		r := run(t, false, nil, q, "rdp", "evie", "--host", "app01", "--user", "x")
		if r.stderr != "" {
			t.Errorf("%s: stderr = %q", q, r.stderr)
		}
	}
}

func TestRootCommandGoesThroughSudo(t *testing.T) {
	r := run(t, false, nil, "vpn", "leo", "--password", "p")
	inv := r.exec(t)
	want := []string{"sudo", "--preserve-env=HOP_USER,HOP_PASSWORD", "--", "/bin/sh", "-c", "openconnect leo"}
	if !slices.Equal(inv.Argv, want) {
		t.Errorf("argv = %q", inv.Argv)
	}
}

func TestMissingParamsWithoutTerminal(t *testing.T) {
	r := run(t, false, nil, "rdp", "evie")
	if r.code != 1 || len(r.sys.executed) != 0 {
		t.Fatalf("code = %d, executed = %d", r.code, len(r.sys.executed))
	}
	if want := "hop: rdp/evie: missing --host, --user (no terminal to ask)\n"; r.stderr != want {
		t.Errorf("stderr = %q, want %q", r.stderr, want)
	}
}

func TestAsksOnlyForMissingParams(t *testing.T) {
	r := run(t, true, []step{{pick: 1}, {input: "ola"}}, "rdp", "evie")
	if r.code != 0 {
		t.Fatalf("code = %d, stderr = %s", r.code, r.stderr)
	}
	if got := r.titles(); !slices.Equal(got, []string{"pick:hop › rdp › evie › host", "input:user"}) {
		t.Errorf("prompts = %q", got)
	}
	if got := r.prompter.calls[0].items; len(got) != 2 || got[1].Name != "app02" {
		t.Errorf("choice items = %+v", got)
	}
	envHas(t, r.exec(t), "HOP_HOST=app02", "HOP_USER=ola", "HOP_DOMAIN=EVIE")
}

func TestFlagsSkipPrompts(t *testing.T) {
	r := run(t, true, []step{{input: "ola"}}, "rdp", "evie", "--host", "app01")
	if got := r.titles(); !slices.Equal(got, []string{"input:user"}) {
		t.Errorf("prompts = %q", got)
	}
}

func TestSecretPromptIsMasked(t *testing.T) {
	r := run(t, true, []step{{input: "s3cr3t"}}, "vpn", "leo")
	if c := r.prompter.calls[0]; c.title != "password" || !c.secret {
		t.Errorf("call = %+v", c)
	}
	envHas(t, r.exec(t), "HOP_PASSWORD=s3cr3t", "HOP_USER=jan")
	if strings.Contains(r.stderr, "s3cr3t") {
		t.Error("secret leaked to stderr")
	}
}

func TestEscOnDirectLeafCancels(t *testing.T) {
	r := run(t, true, []step{{err: tui.ErrBack}}, "rdp", "evie")
	if r.code != 130 || len(r.sys.executed) != 0 || r.stderr != "" {
		t.Errorf("code = %d, executed = %d, stderr = %q", r.code, len(r.sys.executed), r.stderr)
	}
}

func TestCtrlCCancels(t *testing.T) {
	r := run(t, true, []step{{pick: 0}, {err: tui.ErrCancelled}}, "rdp", "evie")
	if r.code != 130 || len(r.sys.executed) != 0 {
		t.Errorf("code = %d", r.code)
	}
}

// --- browsing ---

func TestBrowseFromTop(t *testing.T) {
	// hop -> rdp -> ada (no params)
	r := run(t, true, []step{{pick: 1}, {pick: 1}})
	if got := r.titles(); !slices.Equal(got, []string{"pick:hop", "pick:hop › rdp"}) {
		t.Errorf("prompts = %q", got)
	}
	top := r.prompter.calls[0].items
	if len(top) != 2 || top[0].Name != "vpn" || !top[0].Group || top[0].Description != "VPN connections" {
		t.Errorf("top items = %+v", top)
	}
	if got := r.exec(t).Argv; !slices.Equal(got, []string{"/bin/sh", "-c", "xfreerdp ada"}) {
		t.Errorf("argv = %q", got)
	}
}

func TestBrowseShowsRootBadge(t *testing.T) {
	r := run(t, true, []step{{pick: 0}, {err: tui.ErrCancelled}}, "vpn")
	if it := r.prompter.calls[0].items[0]; it.Name != "leo" || it.Badge != "root" || it.Group {
		t.Errorf("item = %+v", it)
	}
}

func TestBrowseFromGroup(t *testing.T) {
	r := run(t, true, []step{{pick: 0}, {pick: 0}, {input: "ola"}}, "rdp")
	want := []string{"pick:hop › rdp", "pick:hop › rdp › evie › host", "input:user"}
	if got := r.titles(); !slices.Equal(got, want) {
		t.Errorf("prompts = %q", got)
	}
	envHas(t, r.exec(t), "HOP_HOST=app01")
}

func TestEscGoesUpOneLevel(t *testing.T) {
	steps := []step{
		{err: tui.ErrBack}, // in "hop › rdp": back to top
		{pick: 0},          // top: vpn
		{pick: 0},          // vpn: leo
		{err: tui.ErrBack}, // password input: back to vpn
		{err: tui.ErrBack}, // vpn: back to top
		{err: tui.ErrBack}, // top: esc quits
	}
	r := run(t, true, steps, "rdp")
	want := []string{"pick:hop › rdp", "pick:hop", "pick:hop › vpn", "input:password", "pick:hop › vpn", "pick:hop"}
	if got := r.titles(); !slices.Equal(got, want) {
		t.Errorf("prompts =\n%q\nwant\n%q", got, want)
	}
	if r.code != 130 || len(r.sys.executed) != 0 {
		t.Errorf("code = %d, executed = %d", r.code, len(r.sys.executed))
	}
}

func TestBrowseWithoutTerminal(t *testing.T) {
	for _, args := range [][]string{{}, {"rdp"}} {
		r := run(t, false, nil, args...)
		want := strings.TrimSpace("hop " + strings.Join(args, " "))
		if r.code != 1 || !strings.Contains(r.stderr, want+": pick a sub-command") {
			t.Errorf("%v: code = %d, stderr = %q", args, r.code, r.stderr)
		}
	}
}

// --- errors, help, completion ---

func TestUnknownCommand(t *testing.T) {
	r := run(t, false, nil, "rdp", "nope")
	if r.code != 1 || !strings.Contains(r.stderr, `unknown command "nope"`) {
		t.Errorf("code = %d, stderr = %q", r.code, r.stderr)
	}
}

func TestExecErrorIsReported(t *testing.T) {
	cfg, _ := core.Parse([]byte(testConfig))
	sys := &fakeSystem{execErr: fmt.Errorf("boom")}
	var errb bytes.Buffer
	app := &App{Config: cfg, ConfigPath: "/cfg/config.yml", System: sys, Prompter: &fakePrompter{t: t}, Stdout: &bytes.Buffer{}, Stderr: &errb}
	if code := app.Run([]string{"rdp", "ada"}); code != 1 || errb.String() != "hop: boom\n" {
		t.Errorf("code = %d, stderr = %q", code, errb.String())
	}
}

func TestPrompterErrorIsReported(t *testing.T) {
	r := run(t, true, []step{{err: errors.New("tty gone")}}, "rdp")
	if r.code != 1 || !strings.Contains(r.stderr, "tty gone") {
		t.Errorf("code = %d, stderr = %q", r.code, r.stderr)
	}
}

func TestHelp(t *testing.T) {
	r := run(t, false, nil, "--help")
	for _, want := range []string{"Handy Operations Picker", "Config: /cfg/config.yml", "vpn", "VPN connections", "rdp", "--quiet"} {
		if !strings.Contains(r.stdout, want) {
			t.Errorf("root help misses %q:\n%s", want, r.stdout)
		}
	}

	r = run(t, false, nil, "rdp", "evie", "--help")
	for _, want := range []string{"Evie app servers", "--host", "one of: app01, app02", "--domain", "(default EVIE)"} {
		if !strings.Contains(r.stdout, want) {
			t.Errorf("leaf help misses %q:\n%s", want, r.stdout)
		}
	}
}

func TestChoiceCompletion(t *testing.T) {
	r := run(t, false, nil, "__complete", "rdp", "evie", "--host", "")
	if !strings.HasPrefix(r.stdout, "app01\napp02\n") {
		t.Errorf("completion = %q", r.stdout)
	}
}

func TestVersion(t *testing.T) {
	cfg, _ := core.Parse([]byte(testConfig))
	var out bytes.Buffer
	app := &App{Config: cfg, Version: "1.2.3", System: &fakeSystem{}, Prompter: &fakePrompter{t: t}, Stdout: &out, Stderr: &bytes.Buffer{}}
	if code := app.Run([]string{"--version"}); code != 0 || out.String() != "hop version 1.2.3\n" {
		t.Errorf("code = %d, stdout = %q", code, out.String())
	}
}

func TestWithoutConfig(t *testing.T) {
	newApp := func(out *bytes.Buffer, errb *bytes.Buffer) *App {
		return &App{ConfigErr: errors.New("config not found: /x"), Version: "1.0.0", System: &fakeSystem{interactive: true}, Prompter: &fakePrompter{t: t}, Stdout: out, Stderr: errb}
	}
	for _, args := range [][]string{{}, {"rdp", "evie"}} {
		var out, errb bytes.Buffer
		if code := newApp(&out, &errb).Run(args); code != 1 || errb.String() != "hop: config not found: /x\n" {
			t.Errorf("%v: code = %d, stderr = %q", args, code, errb.String())
		}
	}
	for _, args := range [][]string{{"--version"}, {"--help"}} {
		var out, errb bytes.Buffer
		if code := newApp(&out, &errb).Run(args); code != 0 || out.Len() == 0 {
			t.Errorf("%v: code = %d, stdout = %q, stderr = %q", args, code, out.String(), errb.String())
		}
	}
}
