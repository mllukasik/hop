// Package tui has hop's small inline prompts: a picker and a text/secret
// input. They render below the shell prompt (no alt screen), draw on stderr
// so the command's stdout stays clean, and leave a one-line summary behind.
package tui

import (
	"errors"

	tea "charm.land/bubbletea/v2"
)

var (
	// ErrBack means the user pressed esc and wants to go one level up.
	ErrBack = errors.New("back")
	// ErrCancelled means the user quit (q / ctrl+c).
	ErrCancelled = errors.New("cancelled")
)

// Item is one row in the picker.
type Item struct {
	Name        string
	Description string
	Badge       string // e.g. "root"
	Group       bool   // has sub-commands, drawn with a "›"
}

type picker struct{}

func newPicker(title string, items []Item) *picker { return &picker{} }

func (m *picker) Init() tea.Cmd                           { return nil }
func (m *picker) Update(msg tea.Msg) (tea.Model, tea.Cmd) { return m, nil }
func (m *picker) View() tea.View                          { return tea.NewView("") }
func (m *picker) result() (int, error)                    { return -1, nil }

func tea_model(m tea.Model) tea.Model { return m }
