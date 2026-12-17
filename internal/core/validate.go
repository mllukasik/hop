package core

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
)

var (
	nameRe = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_-]*$`)
	// flags hop itself defines, so params can't use them
	reservedParams = keySet("help", "quiet")
)

// Validate checks the command tree. It also fills in defaults
// (a param without a type becomes "text").
func Validate(c *Config) error {
	if len(c.Commands) == 0 {
		return errors.New("no commands defined")
	}
	return validateNodes(c.Commands)
}

func validateNodes(ns Nodes) error {
	seen := map[string]bool{}
	for _, n := range ns {
		if err := validateNode(n); err != nil {
			return err
		}
		if seen[n.Name] {
			return fmt.Errorf("line %d: duplicate command %q", n.line, n.Path())
		}
		seen[n.Name] = true
	}
	return nil
}

func validateNode(n *Node) error {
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
			if p.Default != nil && !slices.Contains(p.Options, *p.Default) {
				return fmt.Errorf("%s: default %q is not one of the options", pw, *p.Default)
			}
		default:
			return fmt.Errorf("%s: unknown type %q (text, secret, choice)", pw, p.Type)
		}
	}
	return nil
}
