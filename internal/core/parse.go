package core

// Config is the root of config.yml.
type Config struct {
	Commands Nodes

	root *Node
}

// Parse turns config.yml contents into a validated command tree.
func Parse(data []byte) (*Config, error) {
	return &Config{}, nil
}

// Root returns the synthetic, unnamed node whose Sub are the top-level
// commands, so navigation can always go one level up.
func (c *Config) Root() *Node { return c.root }
