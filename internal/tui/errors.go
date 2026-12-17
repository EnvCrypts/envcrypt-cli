package tui

import "errors"

// ErrCancelled is returned when the user aborts an operation.
var ErrCancelled = errors.New("operation cancelled")

// ErrNonInteractive is returned when interactive input is required but unavailable.
var ErrNonInteractive = errors.New("non-interactive session")

// Cancelled prints a standardised cancellation message and returns ErrCancelled.
func Cancelled() error {
	printStatus("cancelled", IconWarn, StyleMuted.Render("Operation cancelled"))
	return ErrCancelled
}

type UIError struct {
	Message string
	Err     error
	Hint    string
}

func (e *UIError) Error() string {
	if e == nil {
		return "unknown error"
	}
	return e.Message
}

func (e *UIError) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.Err
}
