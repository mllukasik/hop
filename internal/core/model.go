// Package core is hop's functional core: config model, parsing, validation,
// param resolution and building the command invocation. Everything here is
// pure — no files, no terminal, no environment, no exec. The imperative
// shell (internal/shell/...) feeds it data and carries out what it returns.
package core

import "strings"

// Param types.
const (
	TypeText   = "text"
	TypeSecret = "secret"
	TypeChoice = "choice"
)

// Config is the root of config.yml.
type Config struct {
	Commands Nodes `yaml:"commands"`

	root *Node
}

// Node is a command. It is either a group (has Sub) or a leaf (has Run or Script).
type Node struct {
	Name        string  `yaml:"-"`
	Description string  `yaml:"description"`
	Root        bool    `yaml:"root"`
	Run         string  `yaml:"run"`
	Script      string  `yaml:"script"`
	Params      []Param `yaml:"params"`
	Sub         Nodes   `yaml:"sub"`

	Parent *Node `yaml:"-"`
	line   int
}

// Param is a value collected before running a leaf command.
type Param struct {
	Name    string   `yaml:"name"`
	Type    string   `yaml:"type"`
	Default *string  `yaml:"default"`
	Options []string `yaml:"options"`

	line int
}

// Nodes is an ordered list of commands (YAML mapping order is preserved,
// so the picker shows commands in the order they appear in the file).
type Nodes []*Node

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
