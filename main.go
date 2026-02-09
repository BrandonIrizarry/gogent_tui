package main

import (
	"log"
	"strings"

	"github.com/charmbracelet/bubbles/textarea"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

func main() {
	p := tea.NewProgram(initialModel(), tea.WithAltScreen())

	if _, err := p.Run(); err != nil {
		log.Fatal(err)
	}
}

type errMsg error

type model struct {
	textarea textarea.Model
	viewport viewport.Model
	err      error
}

func initialModel() model {
	ti := textarea.New()
	ti.ShowLineNumbers = false
	ti.FocusedStyle.CursorLine = lipgloss.NewStyle()
	ti.Focus()

	vp := viewport.New(10, 10)

	return model{
		textarea: ti,
		err:      nil,
		viewport: vp,
	}
}

func (m model) Init() tea.Cmd {
	return textarea.Blink
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd
	var cmd tea.Cmd

	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.Type {
		case tea.KeyEsc:
			if m.textarea.Focused() {
				m.textarea.Blur()
			}

		case tea.KeyCtrlC:
			return m, tea.Quit

		case tea.KeyCtrlBackslash:
			m.viewport.SetContent(m.textarea.Value())

		default:
			if !m.textarea.Focused() {
				cmd = m.textarea.Focus()
				cmds = append(cmds, cmd)
			}
		}

	case errMsg:
		m.err = msg
		return m, nil
	}

	m.textarea, cmd = m.textarea.Update(msg)
	cmds = append(cmds, cmd)

	m.viewport, cmd = m.viewport.Update(msg)
	cmds = append(cmds, cmd)

	return m, tea.Batch(cmds...)
}

func (m model) promptView() string {
	var promptView strings.Builder
	promptView.WriteString(m.textarea.View())
	promptView.WriteString("\n\n(ctrl+c to quit)")

	return lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		Render(promptView.String())
}

func (m model) responseView() string {
	var responseView strings.Builder
	responseView.WriteString(m.viewport.View())

	return responseView.String()
}

func (m model) View() string {
	pview := m.promptView()
	rview := m.responseView()

	return lipgloss.JoinHorizontal(lipgloss.Center, pview, rview)
}
