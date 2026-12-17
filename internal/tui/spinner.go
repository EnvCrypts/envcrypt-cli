package tui

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/spinner"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type actionMsg struct{ err error }

type spinnerModel struct {
	spinner  spinner.Model
	title    string
	action   func() error
	quitting bool
	err      error
	started  time.Time
}

func (m spinnerModel) Init() tea.Cmd {
	return tea.Batch(
		m.spinner.Tick,
		func() tea.Msg {
			return actionMsg{err: m.action()}
		},
	)
}

func (m spinnerModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case actionMsg:
		m.quitting = true
		m.err = msg.err
		return m, tea.Quit
	case spinner.TickMsg:
		var cmd tea.Cmd
		m.spinner, cmd = m.spinner.Update(msg)
		return m, cmd
	}
	return m, nil
}

func (m spinnerModel) View() string {
	if m.quitting {
		return ""
	}
	elapsed := time.Since(m.started).Round(time.Millisecond)
	return fmt.Sprintf("%s%s %s",
		m.spinner.View(),
		lipgloss.NewStyle().Foreground(lipgloss.Color("252")).Render(m.title),
		StyleMuted.Render(fmt.Sprintf("(%s)", elapsed)),
	)
}

// RunActionWithSpinner executes an action with a spinner in interactive mode,
// a static progress line in plain mode, or silently in JSON mode.
func RunActionWithSpinner(title string, action func() error) error {
	if currentMode == ModeJSON || isQuiet {
		return action()
	}

	title = strings.TrimSuffix(title, "...")
	started := time.Now()

	if !IsInteractive() {
		printLine(IconWait, title+"...")
		err := action()
		icon := IconCheck
		if err != nil {
			icon = IconCross
		}
		printLine(icon, fmt.Sprintf("%s (%s)", title, time.Since(started).Round(time.Millisecond)))
		return err
	}

	s := spinner.New()
	s.Spinner = spinner.Dot
	s.Style = StylePrimary

	m := spinnerModel{spinner: s, title: title + "...", action: action, err: ErrCancelled, started: started}
	p := tea.NewProgram(m, tea.WithInput(nil), tea.WithOutput(os.Stderr))
	result, err := p.Run()
	if err != nil && !errors.Is(err, tea.ErrInterrupted) {
		return err
	}
	if final, ok := result.(spinnerModel); ok && final.err != ErrCancelled {
		return final.err
	}
	return Cancelled()
}
