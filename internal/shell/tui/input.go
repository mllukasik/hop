package tui

import (
	"fmt"
	"strings"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
)

type input struct {
	label   string
	secret  bool
	ti      textinput.Model
	focus   tea.Cmd
	missing bool

	err  error
	done bool
}

// Input asks for a single non-empty value. With secret=true every typed
// character shows up as '*'. Errors: ErrBack (esc), ErrCancelled (ctrl+c).
func Input(label string, secret bool) (string, error) {
	res, err := run(newInput(label, secret))
	if err != nil {
		return "", err
	}
	return res.(*input).result()
}

func newInput(label string, secret bool) *input {
	ti := textinput.New()
	ti.Prompt = titleStyle.Render(label+":") + " "
	if secret {
		ti.EchoMode = textinput.EchoPassword
		ti.EchoCharacter = '*'
	}
	m := &input{label: label, secret: secret, ti: ti}
	m.focus = m.ti.Focus()
	return m
}

func (m *input) result() (string, error) {
	if m.err != nil {
		return "", m.err
	}
	return m.ti.Value(), nil
}

func (m *input) Init() tea.Cmd { return m.focus }

func (m *input) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if key, ok := msg.(tea.KeyPressMsg); ok {
		switch key.String() {
		case "ctrl+c":
			return m.finish(ErrCancelled)
		case "esc":
			return m.finish(ErrBack)
		case "enter":
			if m.ti.Value() == "" {
				m.missing = true
				return m, nil
			}
			return m.finish(nil)
		}
		m.missing = false
	}
	var cmd tea.Cmd
	m.ti, cmd = m.ti.Update(msg)
	return m, cmd
}

func (m *input) finish(err error) (tea.Model, tea.Cmd) {
	m.err, m.done = err, true
	return m, tea.Quit
}

func (m *input) View() tea.View {
	if m.done {
		if m.err != nil {
			return tea.NewView("")
		}
		val := m.ti.Value()
		if m.secret {
			val = strings.Repeat("*", len([]rune(val)))
		}
		return tea.NewView(fmt.Sprintf("%s %s %s\n", doneStyle.Render("✓"), titleStyle.Render(m.label+":"), val))
	}

	v := m.ti.View()
	if m.missing {
		v += "  " + errStyle.Render("value required")
	}
	return tea.NewView(v + "\n" + helpStyle.Render("enter confirm • esc back • ctrl+c quit"))
}
