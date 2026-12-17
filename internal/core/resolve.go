package core

import (
	"fmt"
	"strings"
)

// Resolution is what is known about a leaf's params before asking the user.
type Resolution struct {
	Values   map[string]string // from flags and defaults
	Defaults []string          // "name=value" for every default used (secrets masked)
	Missing  []Param           // still need a value, in config order
}

// Resolve fills params from flags first, then from defaults.
// Whatever is left ends up in Missing for the shell to ask about.
func Resolve(n *Node, given map[string]string) Resolution {
	r := Resolution{Values: map[string]string{}}
	for _, p := range n.Params {
		if v, ok := given[p.Name]; ok {
			r.Values[p.Name] = v
			continue
		}
		if p.Default != nil {
			r.Values[p.Name] = *p.Default
			shown := *p.Default
			if p.Type == TypeSecret {
				shown = "****"
			}
			r.Defaults = append(r.Defaults, p.Name+"="+shown)
			continue
		}
		r.Missing = append(r.Missing, p)
	}
	return r
}

// Complete merges answers for the missing params and returns every value.
func (r Resolution) Complete(answers map[string]string) (map[string]string, error) {
	values := make(map[string]string, len(r.Values)+len(answers))
	for k, v := range r.Values {
		values[k] = v
	}
	var missing []string
	for _, p := range r.Missing {
		v, ok := answers[p.Name]
		if !ok {
			missing = append(missing, p.Name)
			continue
		}
		values[p.Name] = v
	}
	if len(missing) > 0 {
		return nil, MissingError(missing)
	}
	return values, nil
}

// MissingNames lists the names of params that still need a value.
func (r Resolution) MissingNames() []string {
	names := make([]string, len(r.Missing))
	for i, p := range r.Missing {
		names[i] = p.Name
	}
	return names
}

// MissingError reports params without a value, as flags.
type MissingError []string

func (e MissingError) Error() string {
	return fmt.Sprintf("missing --%s", strings.Join(e, ", --"))
}

// DefaultsNote is the line hop prints when it silently used defaults, or "".
func (r Resolution) DefaultsNote() string {
	if len(r.Defaults) == 0 {
		return ""
	}
	return "using defaults: " + strings.Join(r.Defaults, " ")
}
