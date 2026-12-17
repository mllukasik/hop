// Package tui has hop's small inline prompts: a picker and a text/secret input.
// They render below the shell prompt (no alt screen) and leave a one-line
// summary behind, like fzf.
package tui

import (
	"errors"
	"os"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

var (
	// ErrBack means the user pressed esc and wants to go one level up.
	ErrBack = errors.New("back")
	// ErrCancelled means the user quit (q / ctrl+c).
	ErrCancelled = errors.New("cancelled")
)

var (
	titleStyle    = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("5"))
	cursorStyle   = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("6"))
	selectedStyle = lipgloss.NewStyle().Bold(true)
	descStyle     = lipgloss.NewStyle().Faint(true)
	badgeStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("3"))
	helpStyle     = lipgloss.NewStyle().Faint(true)
	errStyle      = lipgloss.NewStyle().Foreground(lipgloss.Color("1"))
	doneStyle     = lipgloss.NewStyle().Foreground(lipgloss.Color("2"))
)

// run draws on stderr so the script's own stdout stays clean.
func run(m tea.Model) (tea.Model, error) {
	return tea.NewProgram(m, tea.WithOutput(os.Stderr)).Run()
}
