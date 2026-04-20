package ui

import (
	"fmt"
	"time"

	"github.com/charmbracelet/bubbles/spinner"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type spinnerDoneMsg struct {
	err error
}

type spinnerModel struct {
	spinner spinner.Model
	title   string
	done    chan error
	err     error
}

func (m spinnerModel) Init() tea.Cmd {
	return tea.Batch(m.spinner.Tick, waitSpinnerDone(m.done))
}

func waitSpinnerDone(done chan error) tea.Cmd {
	return func() tea.Msg {
		return spinnerDoneMsg{err: <-done}
	}
}

func (m spinnerModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case spinner.TickMsg:
		var cmd tea.Cmd
		m.spinner, cmd = m.spinner.Update(msg)
		return m, cmd
	case spinnerDoneMsg:
		m.err = msg.err
		return m, tea.Quit
	}
	return m, nil
}

func (m spinnerModel) View() string {
	dot := lipgloss.NewStyle().Foreground(pink).Render(m.spinner.View())
	return fmt.Sprintf("\n%s %s\n", dot, m.title)
}

func RunSpinner(title string, minDuration time.Duration, fn func() error) error {
	done := make(chan error, 1)
	start := time.Now()
	go func() {
		err := fn()
		if remain := minDuration - time.Since(start); remain > 0 {
			time.Sleep(remain)
		}
		done <- err
	}()

	s := spinner.New()
	s.Spinner = spinner.Dot
	s.Style = lipgloss.NewStyle().Foreground(pink)

	model := spinnerModel{spinner: s, title: title, done: done}
	final, err := tea.NewProgram(model).Run()
	if err != nil {
		return err
	}
	m, ok := final.(spinnerModel)
	if !ok {
		return fmt.Errorf("erreur interne spinner")
	}
	return m.err
}
