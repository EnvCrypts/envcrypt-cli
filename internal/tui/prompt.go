package tui

import (
	"errors"
	"fmt"
	"strings"
)

func confirmField(expected string) FormField {
	label := fmt.Sprintf(`Type "%s" to confirm:`, expected)
	if expected == "yes" {
		label = `Type "yes" or "y" to confirm:`
	}
	return FormField{Label: label, Required: true, Validate: func(s string) error {
		if s == expected || expected == "yes" && (strings.EqualFold(s, "yes") || strings.EqualFold(s, "y")) {
			return nil
		}
		return fmt.Errorf("that does not match, try again or press esc to cancel")
	}}
}

// ConfirmDangerousAction prompts the user for confirmation.
// If force is true, the confirmation is skipped.
func ConfirmDangerousAction(prompt, expected string, force ...bool) error {
	if len(force) > 0 && force[0] {
		return nil
	}
	if !IsInteractive() {
		hint := ""
		if len(force) > 0 {
			hint = "Use --force to skip the prompt"
		}
		return Error("confirmation required in non-interactive mode", nil, hint)
	}
	printLine(IconWarn, StyleWarn.Render(prompt))
	_, err := RunForm([]FormField{confirmField(expected)}, nil)
	if errors.Is(err, ErrCancelled) {
		return Cancelled()
	}
	return err
}
