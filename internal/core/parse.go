package core

import (
	"fmt"

	"go.yaml.in/yaml/v3"
)

// Parse turns config.yml contents into a validated Config.
// The returned tree has a synthetic, unnamed root node as every top-level
// command's Parent, so navigation can always go one level up.
func Parse(data []byte) (*Config, error) {
	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}
	if err := Validate(&cfg); err != nil {
		return nil, err
	}
	cfg.root = &Node{Sub: cfg.Commands}
	for _, n := range cfg.Commands {
		n.Parent = cfg.root
	}
	return &cfg, nil
}

// Root returns the synthetic, unnamed node whose Sub are the top-level commands.
func (c *Config) Root() *Node { return c.root }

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
	if err := value.Decode((*plain)(n)); err != nil {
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
