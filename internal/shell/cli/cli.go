// Package cli is the shell's entry point: it turns the config into a Cobra
// command tree and drives the flow core → prompts → core → exec.
package cli

import (
	"errors"
	"fmt"
	"io"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/spf13/cobra"

	"github.com/mllukasik/hop/internal/core"
	"github.com/mllukasik/hop/internal/shell/tui"
)

// System is everything the CLI needs from the operating system.
type System interface {
	Interactive() bool
	Env() core.Env
	Exec(core.Invocation) error
}

// Prompter asks the user. tui.Pick and tui.Input in production.
type Prompter interface {
	Pick(title string, items []tui.Item) (int, error)
	Input(label string, secret bool) (string, error)
}

// App is one run of hop with its dependencies.
type App struct {
	Config     *core.Config
	ConfigErr  error // set when the config could not be loaded
	ConfigPath string
	Version    string
	System     System
	Prompter   Prompter
	Stdout     io.Writer
	Stderr     io.Writer

	quiet bool
}

// Run executes hop with the given arguments and returns the exit code:
// 0 on success, 130 when the user backed out, 1 on errors.
func (a *App) Run(args []string) int {
	root := a.rootCommand()
	root.SetArgs(args)
	root.SetOut(a.Stdout)
	root.SetErr(a.Stderr)

	err := root.Execute()
	switch {
	case err == nil:
		return 0
	case errors.Is(err, tui.ErrCancelled), errors.Is(err, tui.ErrBack):
		return 130
	default:
		_, _ = fmt.Fprintln(a.Stderr, "hop:", err)
		return 1
	}
}

func (a *App) rootCommand() *cobra.Command {
	root := &cobra.Command{
		Use:           "hop",
		Version:       a.Version,
		Short:         "Handy Operations Picker",
		Long:          "hop - Handy Operations Picker\n\nRun without arguments to pick a command interactively.\nConfig: " + a.ConfigPath,
		Args:          cobra.NoArgs,
		SilenceUsage:  true,
		SilenceErrors: true,
		RunE:          func(*cobra.Command, []string) error { return a.browse(a.Config.Root()) },
	}
	root.PersistentFlags().BoolVarP(&a.quiet, "quiet", "q", false, "don't print which defaults were used")

	if a.ConfigErr != nil {
		// No commands to offer: --help and --version still work, anything
		// else (including unknown sub-commands and flags) reports the error.
		root.Args = cobra.ArbitraryArgs
		root.FParseErrWhitelist.UnknownFlags = true
		root.RunE = func(*cobra.Command, []string) error { return a.ConfigErr }
		return root
	}
	for _, n := range a.Config.Commands {
		root.AddCommand(a.command(n))
	}
	return root
}

// command builds the Cobra command for a node (recursively for groups).
func (a *App) command(n *core.Node) *cobra.Command {
	c := &cobra.Command{Use: n.Name, Short: n.Description, Args: cobra.NoArgs}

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
func (a *App) browse(n *core.Node) error {
	if !a.System.Interactive() {
		return fmt.Errorf("%s: pick a sub-command (no terminal for the picker)", commandLine(n))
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

		i, err := a.Prompter.Pick(title(cur), pickerItems(cur.Sub))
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
func (a *App) run(n *core.Node, given map[string]string) error {
	res := core.Resolve(n, given)
	if len(res.Missing) > 0 && !a.System.Interactive() {
		return fmt.Errorf("%s: %w (no terminal to ask)", n.Path(), core.MissingError(res.MissingNames()))
	}

	answers, err := a.ask(n, res.Missing)
	if err != nil {
		return err
	}
	values, err := res.Complete(answers)
	if err != nil {
		return err
	}

	if note := res.DefaultsNote(); note != "" && !a.quiet {
		// lipgloss.Fprintln drops the styling when the writer is not a terminal
		_, _ = lipgloss.Fprintln(a.Stderr, lipgloss.NewStyle().Faint(true).Render(note))
	}
	return a.System.Exec(core.Build(n, values, a.System.Env()))
}

// ask prompts for each missing param, in config order.
func (a *App) ask(n *core.Node, missing []core.Param) (map[string]string, error) {
	answers := map[string]string{}
	for _, p := range missing {
		var (
			v   string
			err error
		)
		if p.Type == core.TypeChoice {
			var i int
			i, err = a.Prompter.Pick(title(n)+" › "+p.Name, optionItems(p.Options))
			if err == nil {
				v = p.Options[i]
			}
		} else {
			v, err = a.Prompter.Input(p.Name, p.Type == core.TypeSecret)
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

// title is the picker heading, e.g. "hop › rdp › evie".
func title(n *core.Node) string {
	if p := n.Path(); p != "" {
		return "hop › " + strings.ReplaceAll(p, "/", " › ")
	}
	return "hop"
}

// commandLine is how the user would type the node, e.g. "hop rdp".
func commandLine(n *core.Node) string {
	return strings.TrimSpace("hop " + strings.ReplaceAll(n.Path(), "/", " "))
}
