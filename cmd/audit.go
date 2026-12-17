package cmd

import (
	"fmt"
	"time"

	"github.com/envcrypts/envcrypt-cli/internal/app"
	"github.com/envcrypts/envcrypt-cli/internal/tui"
	"github.com/spf13/cobra"
)

var auditCmd = &cobra.Command{
	Use:   "audit",
	Short: "Audit operations",
	Long: `View audit logs for resources within envcrypt.
Currently, this supports viewing project-level audit logs.`,
	Example: `  envcrypt audit project my-project
  envcrypt audit project my-project --limit 10
  envcrypt audit project my-project --action env.push`,
}

var (
	auditLimit      int
	auditOffset     int
	auditActorEmail string
	auditAction     string
	auditStatus     string
	auditFrom       string
	auditTo         string
)

var auditProjectCmd = &cobra.Command{
	Use:   "project [name]",
	Short: "Audit logs for a project",
	Long: `View detailed audit logs for a specific project.
If no project name is provided, an interactive selector will be shown.

You can filter logs by various criteria such as actor, action type, status, and time range.

Available filters:
  --actor:  Filter by the email of the user who performed the action
  --action: Filter by the specific action type (e.g., env.push, env.pull, membership.change)
  --status: Filter by the outcome status (success, failure)
  --from:   Filter starting from this timestamp (RFC3339 format)
  --to:     Filter up to this timestamp (RFC3339 format)`,
	Example: `  # View the last 50 audit logs (default)
  envcrypt audit project my-project

  # Filter by a specific user and action
  envcrypt audit project my-project --actor user@example.com --action env.push

  # Filter by date range and limit results
  envcrypt audit project my-project --from "2023-10-01T00:00:00Z" --to "2023-10-31T23:59:59Z" --limit 100`,
	Args: cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		var projectName string
		if len(args) == 1 {
			projectName = args[0]
		}

		if projectName == "" {
			picked, err := pickProject(cmd, "Select a project to view audit logs", false)
			if err != nil {
				return err
			}
			projectName = picked
		}

		if auditLimit > 200 {
			auditLimit = 200
		}

		if auditFrom != "" {
			_, err := time.Parse(time.RFC3339, auditFrom)
			if err != nil {
				return tui.Error(fmt.Sprintf("invalid --from time %q", auditFrom), nil, "Use a format like 2026-01-31T00:00:00Z")
			}
		}

		if auditTo != "" {
			_, err := time.Parse(time.RFC3339, auditTo)
			if err != nil {
				return tui.Error(fmt.Sprintf("invalid --to time %q", auditTo), nil, "Use a format like 2026-01-31T00:00:00Z")
			}
		}

		opts := app.AuditOptions{
			Limit:      auditLimit,
			Offset:     auditOffset,
			ActorEmail: auditActorEmail,
			Action:     auditAction,
			Status:     auditStatus,
			From:       auditFrom,
			To:         auditTo,
		}

		resp, err := Application.GetProjectAuditLogs(cmd.Context(), projectName, opts)
		if err != nil {
			return tui.Error("failed to fetch audit logs", err)
		}

		return tui.RunAuditTable(resp.Logs, resp.Pagination.Total)
	},
}

func init() {
	auditProjectCmd.Flags().IntVar(&auditLimit, "limit", 50, "Limit the number of results (max 200)")
	auditProjectCmd.Flags().IntVar(&auditOffset, "offset", 0, "Pagination offset")
	auditProjectCmd.Flags().StringVar(&auditActorEmail, "actor", "", "Filter by actor email")
	auditProjectCmd.Flags().StringVar(&auditAction, "action", "", "Filter by action type (e.g. env.push)")
	auditProjectCmd.Flags().StringVar(&auditStatus, "status", "", "Filter by status (success|failure)")
	auditProjectCmd.Flags().StringVar(&auditFrom, "from", "", "From timestamp (RFC3339)")
	auditProjectCmd.Flags().StringVar(&auditTo, "to", "", "To timestamp (RFC3339)")

	auditCmd.AddCommand(auditProjectCmd)
	rootCmd.AddCommand(auditCmd)
}
