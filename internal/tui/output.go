package tui

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
	"golang.org/x/term"
)

// OutputMode determines how the CLI renders output.
type OutputMode int

const (
	ModeInteractive OutputMode = iota
	ModePlain
	ModeJSON
)

// Package-level state, initialised by InitOutput.
var (
	currentMode OutputMode = ModeInteractive
	isQuiet     bool
)

func init() {
	InitOutput(false, false, false)
}

// InitOutput configures the global output mode. Call once from root PersistentPreRun.
func InitOutput(jsonMode, noColor, quiet bool) {
	switch {
	case jsonMode:
		currentMode = ModeJSON
	case !term.IsTerminal(int(os.Stdout.Fd())) || !term.IsTerminal(int(os.Stderr.Fd())) || os.Getenv("TERM") == "dumb":
		currentMode = ModePlain
	default:
		currentMode = ModeInteractive
	}

	if currentMode != ModeInteractive || noColor || os.Getenv("NO_COLOR") != "" {
		lipgloss.SetColorProfile(termenv.Ascii)
	}

	isQuiet = quiet
}

// Mode returns the active output mode.
func Mode() OutputMode { return currentMode }

// --- JSON helpers ---

func JSONMessage(w io.Writer, level string, msg string) {
	obj := map[string]any{
		"level":   level,
		"message": msg,
		"time":    time.Now().Format(time.RFC3339),
	}
	data, _ := json.Marshal(obj)
	fmt.Fprintln(w, string(data))
}

// JSONData emits arbitrary structured data as JSON to stdout.
func JSONData(v any) {
	data, _ := json.MarshalIndent(v, "", "  ")
	fmt.Fprintln(os.Stdout, string(data))
}

// PlainTimestamp returns a bracketed timestamp for plain mode log lines.
func PlainTimestamp() string {
	return fmt.Sprintf("[%s]", time.Now().Format("15:04:05"))
}
