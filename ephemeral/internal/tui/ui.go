package tui

import tea "charm.land/bubbletea/v2"

type Model struct {
	progress tea.ProgressBar
}

func (m Model) Init() tea.Cmd {
	return nil
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
}
