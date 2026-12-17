package tui

import (
	"fmt"
	"strings"
	"unicode"

	tea "charm.land/bubbletea/v2"
)

const maxVisible = 10

type picker struct {
	title     string
	items     []Item
	matches   []int // indexes into items that pass the filter
	cursor    int   // index into matches
	offset    int   // first visible match
	filtering bool
	filter    string

	chosen int
	err    error
	done   bool
}

// Pick shows the items and returns the index of the chosen one.
// Errors: ErrBack (esc, h), ErrCancelled (q, ctrl+c).
func Pick(title string, items []Item) (int, error) {
	res, err := run(newPicker(title, items))
	if err != nil {
		return -1, err
	}
	return res.(*picker).result()
}

func newPicker(title string, items []Item) *picker {
	m := &picker{title: title, items: items, chosen: -1}
	m.applyFilter()
	return m
}

func (m *picker) result() (int, error) {
	if m.err != nil {
		return -1, m.err
	}
	return m.chosen, nil
}

func (m *picker) Init() tea.Cmd { return nil }

func (m *picker) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	key, ok := msg.(tea.KeyPressMsg)
	if !ok {
		return m, nil
	}
	k := key.String()
	if k == "ctrl+c" {
		return m.finish(ErrCancelled)
	}
	if m.filtering {
		return m.updateFilter(key)
	}

	switch k {
	case "q":
		return m.finish(ErrCancelled)
	case "esc", "h", "left":
		return m.finish(ErrBack)
	case "enter", "l", "right":
		return m.choose()
	case "j", "down":
		m.move(1)
	case "k", "up":
		m.move(-1)
	case "g", "home":
		m.move(-len(m.matches))
	case "G", "end":
		m.move(len(m.matches))
	case "/":
		m.filtering = true
	}
	return m, nil
}

func (m *picker) updateFilter(key tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	switch key.String() {
	case "enter":
		return m.choose()
	case "esc":
		m.filtering, m.filter = false, ""
		m.applyFilter()
	case "backspace":
		if m.filter == "" {
			m.filtering = false
			break
		}
		r := []rune(m.filter)
		m.filter = string(r[:len(r)-1])
		m.applyFilter()
	case "up", "ctrl+k", "ctrl+p":
		m.move(-1)
	case "down", "ctrl+j", "ctrl+n":
		m.move(1)
	default:
		if key.Text != "" && isPrintable(key.Text) {
			m.filter += key.Text
			m.applyFilter()
		}
	}
	return m, nil
}

func (m *picker) choose() (tea.Model, tea.Cmd) {
	if len(m.matches) == 0 {
		return m, nil
	}
	m.chosen = m.matches[m.cursor]
	return m.finish(nil)
}

func (m *picker) finish(err error) (tea.Model, tea.Cmd) {
	m.err, m.done = err, true
	return m, tea.Quit
}

func (m *picker) move(d int) {
	if len(m.matches) == 0 {
		return
	}
	m.cursor = max(0, min(len(m.matches)-1, m.cursor+d))
	if m.cursor < m.offset {
		m.offset = m.cursor
	}
	if m.cursor >= m.offset+maxVisible {
		m.offset = m.cursor - maxVisible + 1
	}
}

// applyFilter keeps items whose name or description contains the filter
// (case-insensitive substring match).
func (m *picker) applyFilter() {
	f := strings.ToLower(m.filter)
	m.matches = m.matches[:0]
	for i, it := range m.items {
		if strings.Contains(strings.ToLower(it.Name+" "+it.Description), f) {
			m.matches = append(m.matches, i)
		}
	}
	m.cursor, m.offset = 0, 0
}

func (m *picker) View() tea.View {
	if m.done {
		// leave a one-line trace in the scrollback, nothing on cancel
		if m.err != nil {
			return tea.NewView("")
		}
		return tea.NewView(fmt.Sprintf("%s %s %s\n",
			doneStyle.Render("✓"), titleStyle.Render(m.title), m.items[m.chosen].Name))
	}

	var b strings.Builder
	b.WriteString(titleStyle.Render(m.title))
	if m.filtering || m.filter != "" {
		b.WriteString("  /" + m.filter)
		if m.filtering {
			b.WriteString("█")
		}
	}
	b.WriteString("\n")

	nameW := 0
	for _, it := range m.items {
		nameW = max(nameW, len([]rune(it.Name)))
	}
	if len(m.matches) == 0 {
		b.WriteString(descStyle.Render("  no matches") + "\n")
	}
	for i := m.offset; i < min(len(m.matches), m.offset+maxVisible); i++ {
		b.WriteString(m.row(m.items[m.matches[i]], nameW, i == m.cursor) + "\n")
	}
	if len(m.matches) > maxVisible {
		b.WriteString(descStyle.Render(fmt.Sprintf("  %d/%d", m.cursor+1, len(m.matches))) + "\n")
	}

	if m.filtering {
		b.WriteString(helpStyle.Render("type to filter • enter select • esc clear"))
	} else {
		b.WriteString(helpStyle.Render("j/k move • / filter • enter select • esc back • q quit"))
	}
	return tea.NewView(b.String())
}

func (m *picker) row(it Item, nameW int, current bool) string {
	name := fmt.Sprintf("%-*s", nameW, it.Name)
	line := "  " + name
	if current {
		line = cursorStyle.Render("› ") + selectedStyle.Render(name)
	}
	if it.Group {
		line += descStyle.Render(" ›")
	} else {
		line += "  "
	}
	if it.Description != "" {
		line += "  " + descStyle.Render(it.Description)
	}
	if it.Badge != "" {
		line += " " + badgeStyle.Render("["+it.Badge+"]")
	}
	return line
}

func isPrintable(s string) bool {
	for _, r := range s {
		if !unicode.IsPrint(r) {
			return false
		}
	}
	return true
}
