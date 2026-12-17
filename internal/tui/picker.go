package tui

import (
	"fmt"
	"os"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

var (
	pickerSelectedStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("0")).
				Background(ColorPrimary).
				PaddingLeft(1).PaddingRight(1)
	pickerItemStyle = lipgloss.NewStyle().PaddingLeft(4)
)

const pickerRows = 10

type pickerModel struct {
	title  string
	items  []string
	filter textinput.Model
	cursor int
	chosen string
	abort  bool
}

func newPickerModel(title string, items []string, cursor int) pickerModel {
	filter := newInput("type to filter")
	filter.Focus()
	return pickerModel{title: title, items: items, filter: filter, cursor: cursor}
}

func (m pickerModel) Init() tea.Cmd { return textinput.Blink }

func (m pickerModel) matches() []string {
	query := strings.ToLower(strings.TrimSpace(m.filter.Value()))
	var matches []string
	for _, item := range m.items {
		if strings.Contains(strings.ToLower(item), query) {
			matches = append(matches, item)
		}
	}
	return matches
}

func (m pickerModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.Type {
		case tea.KeyCtrlC, tea.KeyEsc:
			m.abort = true
			return m, tea.Quit
		case tea.KeyUp, tea.KeyCtrlP:
			m.cursor = max(m.cursor-1, 0)
			return m, nil
		case tea.KeyDown, tea.KeyCtrlN:
			m.cursor = max(min(m.cursor+1, len(m.matches())-1), 0)
			return m, nil
		case tea.KeyEnter:
			if matches := m.matches(); len(matches) > 0 {
				m.chosen = matches[m.cursor]
				return m, tea.Quit
			}
			return m, nil
		}
	}

	before := m.filter.Value()
	var cmd tea.Cmd
	m.filter, cmd = m.filter.Update(msg)
	if m.filter.Value() != before {
		m.cursor = 0
	}
	return m, cmd
}

func (m pickerModel) View() string {
	if m.chosen != "" || m.abort {
		return ""
	}
	matches := m.matches()
	var b strings.Builder
	b.WriteString(fmt.Sprintf("\n  %s\n  %s\n\n", activeStyle.Render(m.title), m.filter.View()))
	start := max(0, min(m.cursor-pickerRows/2, len(matches)-pickerRows))
	for i := start; i < min(start+pickerRows, len(matches)); i++ {
		if i == m.cursor {
			b.WriteString("  " + StylePrimary.Render(">") + pickerSelectedStyle.Render(matches[i]) + "\n")
		} else {
			b.WriteString(pickerItemStyle.Render(matches[i]) + "\n")
		}
	}
	if len(matches) == 0 {
		b.WriteString("    " + StyleMuted.Render("No matches") + "\n")
	}
	if m.filter.Value() != "" || len(matches) > pickerRows {
		b.WriteString("    " + StyleMuted.Render(fmt.Sprintf("%d/%d", len(matches), len(m.items))) + "\n")
	}
	b.WriteString(fmt.Sprintf("\n  %s\n", StyleMuted.Render(PickerNavHint)))
	return b.String()
}

func RunPicker(title string, items []string) (string, error) {
	return RunPickerWithDefault(title, items, "")
}

func RunPickerWithDefault(title string, items []string, defaultItem string) (string, error) {
	if len(items) == 0 {
		return "", fmt.Errorf("no items to pick from")
	}
	if !IsInteractive() {
		return "", ErrNonInteractive
	}

	cursor := 0
	if defaultItem != "" {
		for i, item := range items {
			if item == defaultItem {
				cursor = i
				break
			}
		}
	}

	p := tea.NewProgram(newPickerModel(title, items, cursor), tea.WithOutput(os.Stderr))
	result, err := p.Run()
	if err != nil {
		return "", err
	}
	final, ok := result.(pickerModel)
	if !ok || final.chosen == "" {
		return "", ErrCancelled
	}
	Success(title + ": " + final.chosen)
	return final.chosen, nil
}

func RunEnvPicker(projectName string) (string, error) {
	const other = "Other..."
	picked, err := RunPicker(
		fmt.Sprintf("Select environment for %q", projectName),
		[]string{"dev", "staging", "prod", other},
	)
	if err != nil {
		return "", err
	}
	if picked != other {
		return picked, nil
	}
	vals, err := RunForm([]FormField{{Label: "Environment name", Required: true}}, []string{""})
	if err != nil {
		return "", err
	}
	return vals[0], nil
}
