package tui

import (
	"fmt"
	"net/mail"
	"net/url"
	"os"
	"regexp"
	"slices"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// FormField defines a single input field in a form.
type FormField struct {
	Label       string
	Placeholder string
	Secret      bool
	Required    bool
	Validate    func(string) error // optional validation function
}

type formModel struct {
	fields    []FormField
	inputs    []textinput.Model
	focused   int
	width     int
	done      bool
	err       error
	validErrs []string // per-field validation error messages
}

var (
	labelStyle  = lipgloss.NewStyle().Foreground(ColorMuted)
	activeStyle = lipgloss.NewStyle().Foreground(ColorPrimary)
	cursorStyle = lipgloss.NewStyle().Foreground(ColorPrimary)
	errStyle    = lipgloss.NewStyle().Foreground(ColorError).PaddingLeft(2)
)

const formWidth = 76

func newInput(placeholder string) textinput.Model {
	t := textinput.New()
	t.Cursor.Style = cursorStyle
	t.CharLimit = 256
	t.Width = formWidth - 6
	t.Placeholder = placeholder
	return t
}

func newFormModel(fields []FormField, prefills []string) formModel {
	inputs := make([]textinput.Model, len(fields))
	for i, f := range fields {
		t := newInput(f.Placeholder)
		if f.Secret {
			t.EchoMode = textinput.EchoPassword
			t.EchoCharacter = '•'
		}
		if prefills != nil && i < len(prefills) && prefills[i] != "" {
			t.SetValue(prefills[i])
		}
		inputs[i] = t
	}
	focused := max(0, slices.IndexFunc(inputs, func(t textinput.Model) bool { return t.Value() == "" }))
	inputs[focused].Focus()
	return formModel{fields: fields, inputs: inputs, focused: focused, width: formWidth, validErrs: make([]string, len(fields))}
}

func (m formModel) Init() tea.Cmd {
	return textinput.Blink
}

func (m formModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = min(formWidth, msg.Width)
		for i := range m.inputs {
			m.inputs[i].Width = m.width - 6
		}
		return m, nil
	case tea.KeyMsg:
		switch msg.Type {
		case tea.KeyCtrlC, tea.KeyEsc:
			m.err = ErrCancelled
			return m, tea.Quit
		case tea.KeyEnter:
			for i := 0; i <= m.focused; i++ {
				if !m.validate(i) {
					m.focus(i)
					return m, textinput.Blink
				}
			}
			if m.focused == len(m.inputs)-1 {
				m.done = true
				return m, tea.Quit
			}
			m.focus(m.focused + 1)
			return m, textinput.Blink
		case tea.KeyTab, tea.KeyDown:
			m.focus(m.focused + 1)
			return m, textinput.Blink
		case tea.KeyShiftTab, tea.KeyUp:
			m.focus(m.focused - 1)
			return m, textinput.Blink
		}
	}

	before := m.inputs[m.focused].Value()
	var cmd tea.Cmd
	m.inputs[m.focused], cmd = m.inputs[m.focused].Update(msg)
	if m.inputs[m.focused].Value() != before {
		m.validErrs[m.focused] = ""
	}
	return m, cmd
}

func (m *formModel) focus(i int) {
	m.inputs[m.focused].Blur()
	m.focused = max(0, min(i, len(m.inputs)-1))
	m.inputs[m.focused].Focus()
}

func (m formModel) validate(i int) bool {
	m.validErrs[i] = ""
	val := m.value(i)
	if val == "" {
		if m.fields[i].Required {
			m.validErrs[i] = "This field is required"
		}
	} else if m.fields[i].Validate != nil {
		if err := m.fields[i].Validate(val); err != nil {
			m.validErrs[i] = err.Error()
		}
	}
	return m.validErrs[i] == ""
}

func (m formModel) View() string {
	if m.done || m.err != nil {
		return ""
	}
	var b strings.Builder
	b.WriteString("\n")
	for i, f := range m.fields {
		label, input := labelStyle.Render(f.Label), m.inputs[i]
		if i == m.focused {
			label = activeStyle.Render(f.Label)
		} else {
			input.Prompt = "  "
		}
		b.WriteString(fmt.Sprintf("  %s\n  %s\n", label, input.View()))
		if m.validErrs[i] != "" {
			b.WriteString(errStyle.Width(m.width).Render("⚠ "+m.validErrs[i]) + "\n")
		}
		if i < len(m.fields)-1 {
			b.WriteString("\n")
		}
	}
	hint := FormNavHint
	if len(m.fields) > 1 {
		hint = "tab to move  •  " + hint
	}
	b.WriteString(fmt.Sprintf("\n  %s\n", StyleMuted.Render(hint)))
	return b.String()
}

func (m formModel) value(i int) string {
	if m.fields[i].Secret {
		return m.inputs[i].Value()
	}
	return strings.TrimSpace(m.inputs[i].Value())
}

func (m formModel) values() []string {
	vals := make([]string, len(m.inputs))
	for i := range m.inputs {
		vals[i] = m.value(i)
	}
	return vals
}

func RunForm(fields []FormField, prefills []string) ([]string, error) {
	if !IsInteractive() {
		return nil, ErrNonInteractive
	}
	m := newFormModel(fields, prefills)
	p := tea.NewProgram(m, tea.WithOutput(os.Stderr))
	result, err := p.Run()
	if err != nil {
		return nil, err
	}
	final, ok := result.(formModel)
	if !ok {
		return nil, fmt.Errorf("unexpected model type")
	}
	if !final.done {
		return nil, ErrCancelled
	}
	return final.values(), nil
}

func PasswordFields(label string) []FormField {
	var password string
	return []FormField{
		{Label: label, Secret: true, Required: true, Validate: func(s string) error {
			password = s
			if len([]rune(s)) < 8 {
				return fmt.Errorf("must be at least 8 characters")
			}
			return nil
		}},
		{Label: "Confirm " + label, Secret: true, Required: true, Validate: func(s string) error {
			if s != password {
				return fmt.Errorf("passwords do not match")
			}
			return nil
		}},
	}
}

// --- Built-in validators ---

var (
	projectNameRegex = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_-]{1,62}[a-zA-Z0-9]$`)
	repoRegex        = regexp.MustCompile(`^[a-zA-Z0-9_.-]+/[a-zA-Z0-9_.-]+$`)
)

// ValidateEmail checks for a valid email format.
func ValidateEmail(s string) error {
	if addr, err := mail.ParseAddress(s); err != nil || addr.Address != s {
		return fmt.Errorf("invalid email format")
	}
	return nil
}

// ValidateFileExists checks that a file exists at the given path.
func ValidateFileExists(s string) error {
	info, err := os.Stat(s)
	if err != nil {
		return fmt.Errorf("file %q does not exist", s)
	}
	if info.IsDir() {
		return fmt.Errorf("%q is a directory, not a file", s)
	}
	return nil
}

// ValidateProjectName checks that a project name follows naming rules.
func ValidateProjectName(s string) error {
	if !projectNameRegex.MatchString(s) {
		return fmt.Errorf("project name must be 3-64 chars, start/end with alphanumeric, and contain only letters, digits, hyphens, or underscores")
	}
	return nil
}

func ValidateRepo(s string) error {
	if !repoRegex.MatchString(s) {
		return fmt.Errorf("repository must look like acme/backend")
	}
	return nil
}

// ValidateBackendURL checks that a backend URL is complete and usable.
func ValidateBackendURL(s string) error {
	parsed, err := url.ParseRequestURI(strings.TrimSpace(s))
	if err != nil || parsed.Scheme == "" || parsed.Host == "" {
		return fmt.Errorf("enter a full URL like https://api.example.com or http://localhost:8081")
	}
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return fmt.Errorf("backend URL must start with http:// or https://")
	}
	return nil
}
