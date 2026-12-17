// Package cli is the shell's entry point: it turns the config into a Cobra
// command tree and drives the flow core → prompts → core → exec.
package cli

import (
	"io"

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
	ConfigPath string
	System     System
	Prompter   Prompter
	Stdout     io.Writer
	Stderr     io.Writer
}

// Run executes hop with the given arguments and returns the exit code.
func (a *App) Run(args []string) int { return -1 }
