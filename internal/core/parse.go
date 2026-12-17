package core

import (
	"fmt"

	"go.yaml.in/yaml/v3"
)

// Config is the root of config.yml.
type Config struct {
	Commands Nodes

	root *Node
}

// Parse turns config.yml contents into a validated command tree.
// Mapping order is kept, so the picker shows commands as they appear in
// the file. Unknown keys are errors, reported with their line number.
func Parse(data []byte) (*Config, error) {
	var doc yaml.Node
	if err := yaml.Unmarshal(data, &doc); err != nil {
		return nil, err
	}
	cfg := &Config{}
	cfg.root = &Node{}
	if len(doc.Content) > 0 {
		if err := decodeConfig(doc.Content[0], cfg); err != nil {
			return nil, err
		}
	}
	if err := Validate(cfg); err != nil {
		return nil, err
	}
	cfg.root.Sub = cfg.Commands
	for _, n := range cfg.Commands {
		n.Parent = cfg.root
	}
	return cfg, nil
}

// Root returns the synthetic, unnamed node whose Sub are the top-level
// commands, so navigation can always go one level up.
func (c *Config) Root() *Node { return c.root }

func decodeConfig(v *yaml.Node, cfg *Config) error {
	return eachKey(v, "config", func(k, val *yaml.Node) error {
		switch k.Value {
		case "commands":
			cmds, err := decodeNodes(val, nil)
			cfg.Commands = cmds
			return err
		}
		return unknownKey(k, "config")
	})
}

func decodeNodes(v *yaml.Node, parent *Node) (Nodes, error) {
	var ns Nodes
	err := eachKey(v, "commands", func(k, val *yaml.Node) error {
		n := &Node{Name: k.Value, Parent: parent, line: k.Line}
		if err := decodeNode(val, n); err != nil {
			return err
		}
		ns = append(ns, n)
		return nil
	})
	return ns, err
}

func decodeNode(v *yaml.Node, n *Node) error {
	return eachKey(v, "command "+n.Name, func(k, val *yaml.Node) error {
		switch k.Value {
		case "description":
			return val.Decode(&n.Description)
		case "root":
			return val.Decode(&n.Root)
		case "run":
			return val.Decode(&n.Run)
		case "script":
			return val.Decode(&n.Script)
		case "params":
			if val.Kind != yaml.SequenceNode {
				return fmt.Errorf("line %d: params of %q must be a list", val.Line, n.Name)
			}
			for _, pv := range val.Content {
				p := Param{line: pv.Line}
				if err := decodeParam(pv, &p); err != nil {
					return err
				}
				n.Params = append(n.Params, p)
			}
			return nil
		case "sub":
			sub, err := decodeNodes(val, n)
			n.Sub = sub
			return err
		}
		return unknownKey(k, "command "+n.Name)
	})
}

func decodeParam(v *yaml.Node, p *Param) error {
	return eachKey(v, "param", func(k, val *yaml.Node) error {
		switch k.Value {
		case "name":
			return val.Decode(&p.Name)
		case "type":
			return val.Decode(&p.Type)
		case "default":
			var d string
			if err := val.Decode(&d); err != nil {
				return err
			}
			p.Default = &d
			return nil
		case "options":
			return val.Decode(&p.Options)
		}
		return unknownKey(k, "param "+p.Name)
	})
}

// eachKey calls fn for every key/value pair of a mapping node, in order.
func eachKey(v *yaml.Node, what string, fn func(key, val *yaml.Node) error) error {
	if v.Kind != yaml.MappingNode {
		return fmt.Errorf("line %d: %s must be a mapping", v.Line, what)
	}
	for i := 0; i+1 < len(v.Content); i += 2 {
		if err := fn(v.Content[i], v.Content[i+1]); err != nil {
			return err
		}
	}
	return nil
}

func unknownKey(k *yaml.Node, where string) error {
	return fmt.Errorf("line %d: unknown key %q in %s", k.Line, k.Value, where)
}
