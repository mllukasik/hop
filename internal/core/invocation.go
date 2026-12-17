package core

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
	Argv   []string // Argv[0] may be a bare name to look up in PATH
	Env    []string
	Script string // resolved script path, "" for inline run commands
}

// Build turns a leaf and its param values into an Invocation.
func Build(n *Node, values map[string]string, env Env) Invocation {
	return Invocation{}
}
