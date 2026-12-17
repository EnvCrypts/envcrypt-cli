package tui

import (
	"fmt"
	"os"
	"slices"
	"strings"
	"text/tabwriter"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/lipgloss/table"
	"github.com/envcrypts/envcrypt-cli/internal/config"
	"golang.org/x/term"
)

// noTable is set by the --no-table global flag.
var noTable bool

func SetNoTable(v bool) { noTable = v }

func printTable(headers []string, rows [][]string) {
	if !IsInteractive() || noTable {
		w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
		fmt.Fprintln(w, strings.ToUpper(strings.Join(headers, "\t")))
		for _, row := range rows {
			fmt.Fprintln(w, strings.Join(row, "\t"))
		}
		w.Flush()
		return
	}

	widths := make([]int, len(headers))
	total := len(headers) + 1
	for i, header := range headers {
		widths[i] = lipgloss.Width(header) + 2
		for _, row := range rows {
			widths[i] = max(widths[i], lipgloss.Width(row[i])+2)
		}
		total += widths[i]
	}
	if limit, _, err := term.GetSize(int(os.Stdout.Fd())); err == nil && limit > 0 {
		for widest := slices.Max(widths); total > limit && widest > 3; widest = slices.Max(widths) {
			widths[slices.Index(widths, widest)]--
			total--
		}
	}

	fmt.Println(table.New().
		Border(lipgloss.NormalBorder()).
		BorderStyle(StylePrimary).
		Headers(headers...).
		Rows(rows...).
		StyleFunc(func(row, col int) lipgloss.Style {
			style := lipgloss.NewStyle().Padding(0, 1).Width(widths[col])
			if row == table.HeaderRow {
				return style.Bold(true).Foreground(ColorPrimary)
			}
			if headers[col] == "Status" {
				switch rows[row][col] {
				case "active", "success":
					return style.Foreground(ColorSuccess)
				case "revoked", "failure":
					return style.Foreground(ColorError)
				}
			}
			return style
		}))
}

func RunProjectsTable(projects []config.Project) error {
	rows := make([][]string, len(projects))
	objects := make([]map[string]string, len(projects))
	for i, p := range projects {
		status := "active"
		if p.IsRevoked {
			status = "revoked"
		}
		rows[i] = []string{p.Name, p.Role, status}
		objects[i] = map[string]string{"project": p.Name, "role": p.Role, "status": status}
	}

	switch {
	case currentMode == ModeJSON:
		JSONData(objects)
	case len(rows) == 0:
		printMuted("No projects found.")
	default:
		printTable([]string{"Project", "Role", "Status"}, rows)
	}
	return nil
}

func RunServiceRolesTable(roles []config.ServiceRole) error {
	rows := make([][]string, len(roles))
	objects := make([]map[string]string, len(roles))
	for i, r := range roles {
		rows[i] = []string{r.Name, r.RepoPrincipal}
		objects[i] = map[string]string{"name": r.Name, "repo_principal": r.RepoPrincipal}
	}

	switch {
	case currentMode == ModeJSON:
		JSONData(objects)
	case len(rows) == 0:
		printMuted("No service roles found.")
	default:
		printTable([]string{"Name", "Repo Principal"}, rows)
	}
	return nil
}

func RunAuditTable(logs []config.AuditEntry, total int) error {
	if currentMode == ModeJSON {
		JSONData(append([]config.AuditEntry{}, logs...))
		return nil
	}
	if len(logs) == 0 {
		printMuted("No audit logs found.")
		return nil
	}

	headers := []string{"Time", "Actor", "Action", "Env", "Status"}
	hasDetails := slices.ContainsFunc(logs, func(l config.AuditEntry) bool { return l.ErrorMessage != "" })
	if hasDetails {
		headers = append(headers, "Details")
	}

	rows := make([][]string, len(logs))
	for i, l := range logs {
		actor := l.ActorEmail
		if actor == "" {
			actor = "System"
		}
		env := "-"
		if l.Environment != nil && *l.Environment != "" {
			env = *l.Environment
		}
		rows[i] = []string{l.CreatedAt.Local().Format("Jan 02 15:04"), actor, l.Action, env, l.Status}
		if hasDetails {
			rows[i] = append(rows[i], strings.Join(strings.Fields(l.ErrorMessage), " "))
		}
	}

	printTable(headers, rows)
	printMuted(fmt.Sprintf("Showing %d of %d", len(logs), total))
	return nil
}
