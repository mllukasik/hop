package core

// Resolution is what is known about a leaf's params before asking the user.
type Resolution struct {
	Values   map[string]string // from flags and defaults
	Defaults []string          // "name=value" for every default used, secrets masked
	Missing  []Param           // still need a value, in config order
}

// Resolve fills params from flags first, then from defaults.
// Whatever is left ends up in Missing for the shell to ask about.
func Resolve(n *Node, given map[string]string) Resolution {
	return Resolution{}
}

// Complete merges answers for the missing params and returns every value.
func (r Resolution) Complete(answers map[string]string) (map[string]string, error) {
	return nil, nil
}

// MissingNames lists the names of params that still need a value.
func (r Resolution) MissingNames() []string { return nil }

// DefaultsNote is the line hop prints when it silently used defaults, or "".
func (r Resolution) DefaultsNote() string { return "" }

// MissingError reports params without a value, as flags.
type MissingError []string

func (e MissingError) Error() string { return "" }
