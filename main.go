package main

import (
	"log"
	"os"
	"strings"

	"github.com/charmbracelet/bubbles/textarea"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/glamour"
	"github.com/charmbracelet/lipgloss"
)

func main() {
	p := tea.NewProgram(initialModel(),
		tea.WithAltScreen(),
		tea.WithMouseCellMotion())

	if _, err := p.Run(); err != nil {
		log.Fatal(err)
	}
}

type errMsg error

type model struct {
	textarea textarea.Model
	viewport viewport.Model
	renderer *glamour.TermRenderer
	err      error
}

var logFile *os.File

func initialModel() model {
	var err error

	// Set up logging first. We'll close the file just before
	// returning the [tea.Quit] command. We can do this because we
	// store it in the model's state.
	logFile, err := os.OpenFile("debug.log", os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0600)
	if err != nil {
		panic("FIXME: ouch")
	}
	log.SetOutput(logFile)
	log.SetFlags(log.LstdFlags | log.Lshortfile)

	ti := textarea.New()

	// Remove the vertical bar.
	ti.Prompt = ""

	ti.ShowLineNumbers = false
	ti.FocusedStyle.CursorLine = lipgloss.NewStyle()
	ti.FocusedStyle.Base = lipgloss.NewStyle().
		BorderStyle(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("62"))

	ti.BlurredStyle.Base = lipgloss.NewStyle().
		BorderStyle(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("#444444"))

	ti.Focus()

	const (
		viewportWidth  = 78
		viewportGutter = 2
	)

	vp := viewport.New(viewportWidth, 10)
	vp.Style = lipgloss.NewStyle().
		BorderStyle(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("62")).
		MarginTop(1)

	renderer, err := glamour.NewTermRenderer(
		glamour.WithAutoStyle(),
		glamour.WithWordWrap(viewportWidth-vp.Style.GetHorizontalFrameSize()-viewportGutter),
	)
	if err != nil {
		panic("FIXME: return error, or set error field")
	}

	return model{
		textarea: ti,
		err:      nil,
		viewport: vp,
		renderer: renderer,
	}
}

func (m model) Init() tea.Cmd {
	return textarea.Blink
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd
	var cmd tea.Cmd

	switch msg := msg.(type) {
	case tea.MouseMsg:
		m.textarea.Blur()

	case tea.KeyMsg:
		switch msg.Type {
		case tea.KeyEsc:
			if m.textarea.Focused() {
				m.textarea.Blur()
			}

		case tea.KeyCtrlC:
			logFile.Close()
			return m, tea.Quit

		case tea.KeyCtrlBackslash:
			value, err := m.renderer.Render(m.textarea.Value())
			if err != nil {
				panic("FIXME: error getting response view")
			}

			m.viewport.SetContent(value)
			m.textarea.Reset()
			m.textarea.Blur()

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

	return promptView.String()
}

func (m model) responseView() string {
	return m.viewport.View()
}

func (m model) View() string {
	pview := m.promptView()
	rview := m.responseView()

	return lipgloss.JoinHorizontal(lipgloss.Center, pview, rview)
}
