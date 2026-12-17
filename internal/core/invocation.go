package core

import (
	"path/filepath"
	"strings"
)

// Env is the slice of the outside world needed to build an invocation.
// The shell gathers it; core never looks it up itself.
type Env struct {
	ConfigDir string   // relative script paths resolve against this
	Home      string   // for "~/" in script paths
	Euid      int      // 0 means hop already runs as root
	Base      []string // the current environment, KEY=VALUE
}

// Invocation is exactly what the shell should execve.
type Invocation struct {
	Argv []string // Argv[0] may be a bare name to look up in PATH
	Env  []string
	// Script is the resolved script path, "" for inline run commands.
	Script string
}

// Build turns a leaf and its param values into an Invocation.
// Params go in as HOP_<NAME> variables, never as arguments, so secrets
// don't show up in ps. root: true wraps the command in sudo and keeps
// exactly those variables (sudo drops the environment by default).
func Build(n *Node, values map[string]string, env Env) Invocation {
	var inv Invocation
	if n.Run != "" {
		inv.Argv = []string{"/bin/sh", "-c", n.Run}
	} else {
		inv.Script = ScriptPath(n.Script, env)
		inv.Argv = []string{inv.Script}
	}

	inv.Env = append([]string(nil), env.Base...)
	var names []string
	for _, p := range n.Params {
		inv.Env = append(inv.Env, p.EnvName()+"="+values[p.Name])
		names = append(names, p.EnvName())
	}

	if n.Root && env.Euid != 0 {
		pre := []string{"sudo"}
		if len(names) > 0 {
			pre = append(pre, "--preserve-env="+strings.Join(names, ","))
		}
		inv.Argv = append(append(pre, "--"), inv.Argv...)
	}
	return inv
}

// ScriptPath resolves "~/x", absolute and config-relative script paths.
func ScriptPath(script string, env Env) string {
	switch {
	case strings.HasPrefix(script, "~/"):
		return filepath.Join(env.Home, script[2:])
	case filepath.IsAbs(script):
		return script
	default:
		return filepath.Join(env.ConfigDir, script)
	}
}
