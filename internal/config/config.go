// Package config loads and validates hop's config.yml.
package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"go.yaml.in/yaml/v3"
)

// Param types.
const (
	TypeText   = "text"
	TypeSecret = "secret"
	TypeChoice = "choice"
)

// Config is the root of config.yml.
type Config struct {
	Commands Nodes `yaml:"commands"`

	// Path is the file the config was loaded from.
	Path string `yaml:"-"`
	// Dir is the directory relative script paths are resolved against.
	Dir string `yaml:"-"`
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

// DefaultPath returns $HOP_CONFIG or ~/.hop/config.yml.
func DefaultPath() (string, error) {
	if p := os.Getenv("HOP_CONFIG"); p != "" {
		return p, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".hop", "config.yml"), nil
}

// Load reads, parses and validates the config at path.
func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("config not found: %s (start from examples/config.yml)", path)
	}
	if err != nil {
		return nil, err
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	cfg.Path = abs
	cfg.Dir = filepath.Dir(abs)

	if err := cfg.validate(); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return &cfg, nil
}

// UnmarshalYAML keeps the mapping order and sets Name/Parent on each node.
func (ns *Nodes) UnmarshalYAML(value *yaml.Node) error {
	if value.Kind != yaml.MappingNode {
		return fmt.Errorf("line %d: expected a mapping of commands", value.Line)
	}
	for i := 0; i < len(value.Content); i += 2 {
		key, val := value.Content[i], value.Content[i+1]
		n := &Node{Name: key.Value, line: key.Line}
		if err := val.Decode(n); err != nil {
			return err
		}
		*ns = append(*ns, n)
	}
	return nil
}

var nodeKeys = keySet("description", "root", "run", "script", "params", "sub")

// UnmarshalYAML rejects unknown keys (typos like "scirpt") with a line number.
func (n *Node) UnmarshalYAML(value *yaml.Node) error {
	if value.Kind != yaml.MappingNode {
		return fmt.Errorf("line %d: command %q must be a mapping", value.Line, n.Name)
	}
	if err := checkKeys(value, nodeKeys, "command "+n.Name); err != nil {
		return err
	}
	type plain Node
	p := (*plain)(n)
	if err := value.Decode(p); err != nil {
		return err
	}
	for _, s := range n.Sub {
		s.Parent = n
	}
	return nil
}

var paramKeys = keySet("name", "type", "default", "options")

// UnmarshalYAML rejects unknown keys in params.
func (p *Param) UnmarshalYAML(value *yaml.Node) error {
	if value.Kind != yaml.MappingNode {
		return fmt.Errorf("line %d: param must be a mapping", value.Line)
	}
	if err := checkKeys(value, paramKeys, "param"); err != nil {
		return err
	}
	type plain Param
	if err := value.Decode((*plain)(p)); err != nil {
		return err
	}
	p.line = value.Line
	return nil
}

func keySet(keys ...string) map[string]bool {
	m := make(map[string]bool, len(keys))
	for _, k := range keys {
		m[k] = true
	}
	return m
}

func checkKeys(value *yaml.Node, allowed map[string]bool, what string) error {
	for i := 0; i < len(value.Content); i += 2 {
		k := value.Content[i]
		if !allowed[k.Value] {
			return fmt.Errorf("line %d: unknown key %q in %s", k.Line, k.Value, what)
		}
	}
	return nil
}

var (
	nameRe = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_-]*$`)
	// flags hop itself defines, so params can't use them
	reservedParams = keySet("help", "quiet")
)

func (c *Config) validate() error {
	if len(c.Commands) == 0 {
		return errors.New("no commands defined")
	}
	return validateNodes(c.Commands)
}

func validateNodes(ns Nodes) error {
	seen := map[string]bool{}
	for _, n := range ns {
		if err := n.validate(); err != nil {
			return err
		}
		if seen[n.Name] {
			return fmt.Errorf("line %d: duplicate command %q", n.line, n.Path())
		}
		seen[n.Name] = true
	}
	return nil
}

func (n *Node) validate() error {
	where := fmt.Sprintf("line %d: command %q", n.line, n.Path())
	if !nameRe.MatchString(n.Name) {
		return fmt.Errorf("%s: invalid name (letters, digits, '-' and '_' only)", where)
	}

	kinds := 0
	for _, set := range []bool{n.Run != "", n.Script != "", n.IsGroup()} {
		if set {
			kinds++
		}
	}
	if kinds != 1 {
		return fmt.Errorf("%s: needs exactly one of run, script or sub", where)
	}

	if n.IsGroup() {
		if len(n.Params) > 0 || n.Root {
			return fmt.Errorf("%s: params and root belong on leaf commands, not on a group with sub", where)
		}
		return validateNodes(n.Sub)
	}

	seen := map[string]bool{}
	for i := range n.Params {
		p := &n.Params[i]
		pw := fmt.Sprintf("line %d: %s: param %q", p.line, n.Path(), p.Name)
		if !nameRe.MatchString(p.Name) {
			return fmt.Errorf("%s: invalid name", pw)
		}
		if reservedParams[p.Name] {
			return fmt.Errorf("%s: name is reserved by hop", pw)
		}
		if seen[p.Name] {
			return fmt.Errorf("%s: duplicate param", pw)
		}
		seen[p.Name] = true

		if p.Type == "" {
			p.Type = TypeText
		}
		switch p.Type {
		case TypeText, TypeSecret:
			if len(p.Options) > 0 {
				return fmt.Errorf("%s: options are only allowed for type choice", pw)
			}
		case TypeChoice:
			if len(p.Options) == 0 {
				return fmt.Errorf("%s: type choice needs options", pw)
			}
			if p.Default != nil && !contains(p.Options, *p.Default) {
				return fmt.Errorf("%s: default %q is not one of the options", pw, *p.Default)
			}
		default:
			return fmt.Errorf("%s: unknown type %q (text, secret, choice)", pw, p.Type)
		}
	}
	return nil
}

func contains(xs []string, s string) bool {
	for _, x := range xs {
		if x == s {
			return true
		}
	}
	return false
}
