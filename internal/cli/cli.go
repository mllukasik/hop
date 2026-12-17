// Package cli wires config.yml into a Cobra command tree and the TUI.
package cli

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/spf13/cobra"

	"github.com/mllukasik/hop/internal/config"
	"github.com/mllukasik/hop/internal/runner"
	"github.com/mllukasik/hop/internal/tui"
)

type app struct {
	cfg   *config.Config
	root  *config.Node // synthetic node holding the top-level commands
	quiet bool
}

// Execute runs hop and returns the process exit code.
func Execute() int {
	path, err := config.DefaultPath()
	if err == nil {
		var cfg *config.Config
		cfg, err = config.Load(path)
		if err == nil {
			return execute(cfg)
		}
	}
	fmt.Fprintln(os.Stderr, "hop:", err)
	return 1
}

func execute(cfg *config.Config) int {
	a := &app{cfg: cfg, root: &config.Node{Sub: cfg.Commands}}
	for _, n := range cfg.Commands {
		n.Parent = a.root
	}

	rootCmd := &cobra.Command{
		Use:           "hop",
		Short:         "Handy Operations Picker",
		Long:          "hop - Handy Operations Picker\n\nRun without arguments to pick a command interactively.\nConfig: " + cfg.Path,
		Args:          cobra.NoArgs,
		SilenceUsage:  true,
		SilenceErrors: true,
		RunE:          func(*cobra.Command, []string) error { return a.browse(a.root) },
	}
	rootCmd.PersistentFlags().BoolVarP(&a.quiet, "quiet", "q", false, "don't print which defaults were used")
	for _, n := range cfg.Commands {
		rootCmd.AddCommand(a.command(n))
	}

	err := rootCmd.Execute()
	switch {
	case err == nil:
		return 0
	case errors.Is(err, tui.ErrCancelled), errors.Is(err, tui.ErrBack):
		return 130
	default:
		fmt.Fprintln(os.Stderr, "hop:", err)
		return 1
	}
}

// command builds the Cobra command for a node (recursively for groups).
func (a *app) command(n *config.Node) *cobra.Command {
	c := &cobra.Command{
		Use:   n.Name,
		Short: n.Description,
		Args:  cobra.NoArgs,
	}

	if n.IsGroup() {
		for _, s := range n.Sub {
			c.AddCommand(a.command(s))
		}
		// "hop rdp" with no sub-command: pick one
		c.RunE = func(*cobra.Command, []string) error { return a.browse(n) }
		return c
	}

	for _, p := range n.Params {
		usage := p.Type
		if p.Type == config.TypeChoice {
			usage = "one of: " + strings.Join(p.Options, ", ")
		}
		if p.Default != nil && p.Type != config.TypeSecret {
			usage += " (default " + *p.Default + ")"
		}
		c.Flags().String(p.Name, "", usage)
		if p.Type == config.TypeChoice {
			opts := p.Options
			_ = c.RegisterFlagCompletionFunc(p.Name, func(*cobra.Command, []string, string) ([]string, cobra.ShellCompDirective) {
				return opts, cobra.ShellCompDirectiveNoFileComp
			})
		}
	}
	c.RunE = func(cmd *cobra.Command, _ []string) error {
		given := map[string]string{}
		for _, p := range n.Params {
			if f := cmd.Flags().Lookup(p.Name); f.Changed {
				given[p.Name] = f.Value.String()
			}
		}
		values, err := a.resolve(n, given)
		if err != nil {
			return err
		}
		return runner.Exec(a.cfg, n, values)
	}
	return c
}

// browse walks the command tree with the picker, starting at n,
// then collects params and runs the chosen leaf. Esc goes one level up.
func (a *app) browse(n *config.Node) error {
	if !interactive() {
		what := "hop"
		if p := n.Path(); p != "" {
			what = "hop " + strings.ReplaceAll(p, "/", " ")
		}
		return fmt.Errorf("%s: pick a sub-command (no terminal for the picker)", what)
	}
	cur := n
	for {
		if !cur.IsGroup() {
			values, err := a.resolve(cur, nil)
			if errors.Is(err, tui.ErrBack) {
				cur = cur.Parent
				continue
			}
			if err != nil {
				return err
			}
			return runner.Exec(a.cfg, cur, values)
		}

		items := make([]tui.Item, len(cur.Sub))
		for i, s := range cur.Sub {
			items[i] = tui.Item{Name: s.Name, Description: s.Description, Group: s.IsGroup()}
			if s.Root {
				items[i].Badge = "root"
			}
		}
		i, err := tui.Pick(a.title(cur), items)
		if errors.Is(err, tui.ErrBack) {
			if cur.Parent == nil {
				return tui.ErrCancelled
			}
			cur = cur.Parent
			continue
		}
		if err != nil {
			return err
		}
		cur = cur.Sub[i]
	}
}

// resolve fills in every param of leaf n: flags first, then defaults
// (silently, with a note on stderr), then the TUI for whatever is left.
func (a *app) resolve(n *config.Node, given map[string]string) (map[string]string, error) {
	values := map[string]string{}
	var defaults, missing []string

	for _, p := range n.Params {
		if v, ok := given[p.Name]; ok {
			values[p.Name] = v
			continue
		}
		if p.Default != nil {
			values[p.Name] = *p.Default
			shown := *p.Default
			if p.Type == config.TypeSecret {
				shown = "****"
			}
			defaults = append(defaults, p.Name+"="+shown)
			continue
		}
		missing = append(missing, p.Name)
	}

	if len(missing) > 0 && !interactive() {
		return nil, fmt.Errorf("%s: missing --%s (no terminal to ask)", n.Path(), strings.Join(missing, ", --"))
	}

	for _, p := range n.Params {
		if _, ok := values[p.Name]; ok {
			continue
		}
		var (
			v   string
			err error
		)
		switch p.Type {
		case config.TypeChoice:
			items := make([]tui.Item, len(p.Options))
			for i, o := range p.Options {
				items[i] = tui.Item{Name: o}
			}
			var i int
			i, err = tui.Pick(a.title(n)+" › "+p.Name, items)
			if err == nil {
				v = p.Options[i]
			}
		default:
			v, err = tui.Input(p.Name, p.Type == config.TypeSecret)
		}
		if err != nil {
			return nil, err
		}
		values[p.Name] = v
	}

	if len(defaults) > 0 && !a.quiet {
		// lipgloss.Fprintln drops the styling when stderr is not a terminal
		lipgloss.Fprintln(os.Stderr, lipgloss.NewStyle().Faint(true).Render("using defaults: "+strings.Join(defaults, " ")))
	}
	return values, nil
}

func (a *app) title(n *config.Node) string {
	if p := n.Path(); p != "" {
		return "hop › " + strings.ReplaceAll(p, "/", " › ")
	}
	return "hop"
}

// interactive reports whether we can draw the TUI (stdin and stderr are terminals).
func interactive() bool {
	for _, f := range []*os.File{os.Stdin, os.Stderr} {
		st, err := f.Stat()
		if err != nil || st.Mode()&os.ModeCharDevice == 0 {
			return false
		}
	}
	return true
}
