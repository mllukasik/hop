// Package cli is the entry point of the shell: it turns the config into a
// Cobra command tree and drives the flow core → TUI → core → exec.
package cli

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/spf13/cobra"

	"github.com/mllukasik/hop/internal/core"
	"github.com/mllukasik/hop/internal/shell/system"
	"github.com/mllukasik/hop/internal/shell/tui"
)

type app struct {
	cfg     *core.Config
	cfgPath string
	quiet   bool
}

// Execute runs hop and returns the process exit code.
func Execute() int {
	path, err := system.ConfigPath()
	if err != nil {
		return fail(err)
	}
	cfg, abs, err := system.LoadConfig(path)
	if err != nil {
		return fail(err)
	}
	a := &app{cfg: cfg, cfgPath: abs}

	err = a.rootCommand().Execute()
	switch {
	case err == nil:
		return 0
	case errors.Is(err, tui.ErrCancelled), errors.Is(err, tui.ErrBack):
		return 130
	default:
		return fail(err)
	}
}

func fail(err error) int {
	fmt.Fprintln(os.Stderr, "hop:", err)
	return 1
}

func (a *app) rootCommand() *cobra.Command {
	root := &cobra.Command{
		Use:           "hop",
		Short:         "Handy Operations Picker",
		Long:          "hop - Handy Operations Picker\n\nRun without arguments to pick a command interactively.\nConfig: " + a.cfgPath,
		Args:          cobra.NoArgs,
		SilenceUsage:  true,
		SilenceErrors: true,
		RunE:          func(*cobra.Command, []string) error { return a.browse(a.cfg.Root()) },
	}
	root.PersistentFlags().BoolVarP(&a.quiet, "quiet", "q", false, "don't print which defaults were used")
	for _, n := range a.cfg.Commands {
		root.AddCommand(a.command(n))
	}
	return root
}

// command builds the Cobra command for a node (recursively for groups).
func (a *app) command(n *core.Node) *cobra.Command {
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
		c.Flags().String(p.Name, "", flagUsage(p))
		if p.Type == core.TypeChoice {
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
		return a.run(n, given)
	}
	return c
}

func flagUsage(p core.Param) string {
	usage := p.Type
	if p.Type == core.TypeChoice {
		usage = "one of: " + strings.Join(p.Options, ", ")
	}
	if p.Default != nil && p.Type != core.TypeSecret {
		usage += " (default " + *p.Default + ")"
	}
	return usage
}

// browse walks the command tree with the picker, starting at n.
// Esc goes one level up; esc at the top quits.
func (a *app) browse(n *core.Node) error {
	if !system.Interactive() {
		return fmt.Errorf("%s: pick a sub-command (no terminal for the picker)", strings.TrimSpace("hop "+strings.ReplaceAll(n.Path(), "/", " ")))
	}
	cur := n
	for {
		if !cur.IsGroup() {
			err := a.run(cur, nil)
			if errors.Is(err, tui.ErrBack) {
				cur = cur.Parent
				continue
			}
			return err
		}

		i, err := tui.Pick(title(cur), pickerItems(cur.Sub))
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

// run resolves the leaf's params (asking for missing ones) and execs it.
func (a *app) run(n *core.Node, given map[string]string) error {
	res := core.Resolve(n, given)
	if len(res.Missing) > 0 && !system.Interactive() {
		return fmt.Errorf("%s: %w (no terminal to ask)", n.Path(), core.MissingError(res.MissingNames()))
	}

	answers, err := ask(n, res.Missing)
	if err != nil {
		return err
	}
	values, err := res.Complete(answers)
	if err != nil {
		return err
	}

	if note := res.DefaultsNote(); note != "" && !a.quiet {
		// lipgloss.Fprintln drops the styling when stderr is not a terminal
		lipgloss.Fprintln(os.Stderr, lipgloss.NewStyle().Faint(true).Render(note))
	}
	return system.Exec(core.Build(n, values, system.Env(a.cfgPath)))
}

// ask prompts for each missing param in order.
func ask(n *core.Node, missing []core.Param) (map[string]string, error) {
	answers := map[string]string{}
	for _, p := range missing {
		var (
			v   string
			err error
		)
		if p.Type == core.TypeChoice {
			var i int
			i, err = tui.Pick(title(n)+" › "+p.Name, optionItems(p.Options))
			if err == nil {
				v = p.Options[i]
			}
		} else {
			v, err = tui.Input(p.Name, p.Type == core.TypeSecret)
		}
		if err != nil {
			return nil, err
		}
		answers[p.Name] = v
	}
	return answers, nil
}

func pickerItems(ns core.Nodes) []tui.Item {
	items := make([]tui.Item, len(ns))
	for i, s := range ns {
		items[i] = tui.Item{Name: s.Name, Description: s.Description, Group: s.IsGroup()}
		if s.Root {
			items[i].Badge = "root"
		}
	}
	return items
}

func optionItems(opts []string) []tui.Item {
	items := make([]tui.Item, len(opts))
	for i, o := range opts {
		items[i] = tui.Item{Name: o}
	}
	return items
}

func title(n *core.Node) string {
	if p := n.Path(); p != "" {
		return "hop › " + strings.ReplaceAll(p, "/", " › ")
	}
	return "hop"
}
