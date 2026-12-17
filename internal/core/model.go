// Package core is hop's functional core: config model, parsing, validation,
// param resolution and building the command invocation. Everything here is
// pure: no files, no terminal, no environment, no exec. The imperative
// shell (internal/shell/...) feeds it data and carries out what it returns.
package core

import "strings"

// Param types.
const (
	TypeText   = "text"
	TypeSecret = "secret"
	TypeChoice = "choice"
)

// Node is a command. It is either a group (has Sub) or a leaf (has Run or Script).
type Node struct {
	Name        string
	Description string
	Root        bool
	Run         string
	Script      string
	Params      []Param
	Sub         Nodes

	Parent *Node

	line int // position in config.yml, for error messages
}

// Nodes is an ordered list of commands.
type Nodes []*Node

// Param is a value collected before running a leaf command.
type Param struct {
	Name    string
	Type    string
	Default *string
	Options []string

	line int
}

// IsGroup reports whether the node only groups other commands.
func (n *Node) IsGroup() bool { return len(n.Sub) > 0 }

// Path returns the node's path from the top level, e.g. "rdp/evie".
func (n *Node) Path() string {
	var parts []string
	for cur := n; cur != nil && cur.Name != ""; cur = cur.Parent {
		parts = append([]string{cur.Name}, parts...)
	}
	return strings.Join(parts, "/")
}

// EnvName is the environment variable a param is passed in, e.g. HOP_USER.
func (p Param) EnvName() string {
	return "HOP_" + strings.ToUpper(strings.ReplaceAll(p.Name, "-", "_"))
}
