package tui

import (
	"fmt"
	"strings"
	"testing"

	"github.com/charmbracelet/bubbles/cursor"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/stretchr/testify/require"
)

var (
	enter = tea.KeyMsg{Type: tea.KeyEnter}
	tab   = tea.KeyMsg{Type: tea.KeyTab}
	down  = tea.KeyMsg{Type: tea.KeyDown}
	ctrlU = tea.KeyMsg{Type: tea.KeyCtrlU}
)

func typed(s string) tea.Msg { return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(s)} }

func send(m tea.Model, msgs ...tea.Msg) tea.Model {
	for _, msg := range msgs {
		m, _ = m.Update(msg)
	}
	return m
}

func TestFormSubmitReturnsToSkippedRequiredField(t *testing.T) {
	m := send(newFormModel([]FormField{{Label: "Email", Required: true}, {Label: "Backend URL"}}, nil), tab, enter)

	require.False(t, m.(formModel).done)
	require.Equal(t, 0, m.(formModel).focused)
	require.Contains(t, m.View(), "This field is required")

	m = send(m, typed(" a@b.c "), enter, enter)
	require.True(t, m.(formModel).done)
	require.Equal(t, []string{"a@b.c", ""}, m.(formModel).values())
}

func TestFormErrorClearsOnlyOnEdit(t *testing.T) {
	m := send(newFormModel([]FormField{{Label: "Email", Required: true, Validate: ValidateEmail}}, nil), typed("Al <a@b.c>"), enter)
	require.Contains(t, m.View(), "invalid email format")

	m = send(m, cursor.Blink(), cursor.BlinkMsg{}, tea.KeyMsg{Type: tea.KeyLeft})
	require.Contains(t, m.View(), "invalid email format")

	m = send(m, typed("x"))
	require.NotContains(t, m.View(), "invalid email format")
}

func TestPasswordFieldsMustMatch(t *testing.T) {
	m := send(newFormModel(append(PasswordFields("Password"), FormField{Label: "Backend URL"}), nil), typed("hunter2"), enter)
	require.Contains(t, m.View(), "must be at least 8 characters")

	m = send(m, typed(" "), tab, typed("hunter2"), enter)
	require.Contains(t, m.View(), "passwords do not match")

	m = send(m, typed(" "), enter, enter)
	require.True(t, m.(formModel).done)
	require.Equal(t, []string{"hunter2 ", "hunter2 ", ""}, m.(formModel).values())
}

func TestConfirmPromptStaysOpenUntilItMatches(t *testing.T) {
	m := send(newFormModel([]FormField{confirmField("my-project")}, nil), typed("y"), enter)
	require.False(t, m.(formModel).done)
	require.Contains(t, m.View(), "does not match")

	m = send(m, ctrlU, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("my-project\n"), Paste: true}, enter)
	require.True(t, m.(formModel).done)

	m = send(newFormModel([]FormField{confirmField("yes")}, nil), typed("Y"), enter)
	require.True(t, m.(formModel).done)
}

func TestPickerFilter(t *testing.T) {
	InitOutput(false, true, false)
	items := make([]string, 25)
	for i := range items {
		items[i] = fmt.Sprintf("Item-%02d", i+1)
	}

	m := send(newPickerModel("Select", items, 12))
	require.Equal(t, pickerRows, strings.Count(m.View(), "Item-"))
	require.Contains(t, m.View(), "> Item-13")
	require.Contains(t, m.View(), "25/25")

	m = send(m, typed("item-2"), down)
	require.Contains(t, m.View(), "> Item-21")
	require.Contains(t, m.View(), "6/25")
	require.Equal(t, "Item-21", send(m, enter).(pickerModel).chosen)

	m = send(m, typed("zzz"), down, enter)
	require.Contains(t, m.View(), "No matches")
	require.Empty(t, m.(pickerModel).chosen)
}
