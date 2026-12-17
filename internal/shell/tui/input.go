package tui

import tea "charm.land/bubbletea/v2"

type input struct{}

func newInput(label string, secret bool) *input { return &input{} }

func (m *input) result() (string, error) { return "", nil }

func (m *input) Init() tea.Cmd                           { return nil }
func (m *input) Update(msg tea.Msg) (tea.Model, tea.Cmd) { return m, nil }
func (m *input) View() tea.View                          { return tea.NewView("") }
