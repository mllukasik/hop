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
	missing bool

	err  error
	done bool
}

// Input asks for a single value. With secret=true every typed character
// shows up as '*'. Errors: ErrBack (esc), ErrCancelled (ctrl+c).
func Input(label string, secret bool) (string, error) {
	ti := textinput.New()
	ti.Prompt = titleStyle.Render(label+":") + " "
	if secret {
		ti.EchoMode = textinput.EchoPassword
		ti.EchoCharacter = '*'
	}
	m := &input{label: label, secret: secret, ti: ti}

	res, err := run(m)
	if err != nil {
		return "", err
	}
	in := res.(*input)
	if in.err != nil {
		return "", in.err
	}
	return in.ti.Value(), nil
}

func (m *input) Init() tea.Cmd { return m.ti.Focus() }

func (m *input) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if key, ok := msg.(tea.KeyPressMsg); ok {
		switch key.String() {
		case "ctrl+c":
			m.err, m.done = ErrCancelled, true
			return m, tea.Quit
		case "esc":
			m.err, m.done = ErrBack, true
			return m, tea.Quit
		case "enter":
			if m.ti.Value() == "" {
				m.missing = true
				return m, nil
			}
			m.done = true
			return m, tea.Quit
		}
		m.missing = false
	}
	var cmd tea.Cmd
	m.ti, cmd = m.ti.Update(msg)
	return m, cmd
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
