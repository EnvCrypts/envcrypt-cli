package cmd

import (
	"fmt"

	"github.com/envcrypts/envcrypt-cli/internal/tui"
	"github.com/spf13/cobra"
)

var (
	revokeProject string
	revokeEmail   string
	revokeForce   bool
)

var revokeCmd = &cobra.Command{
	Use:   "revoke [project]",
	Short: "Revoke a user's access to a project",
	Long: `Revoke a user's access to a project without removing the member.

Use --force to skip the confirmation prompt.

Examples:
  envcrypt revoke my-project --email user@example.com
  envcrypt revoke --force`,
	Args:         cobra.MaximumNArgs(1),
	SilenceUsage: true,

	RunE: func(cmd *cobra.Command, args []string) error {
		projectName := revokeProject
		if projectName == "" && len(args) == 1 {
			projectName = args[0]
		}

		// Pick project from list if not provided
		if projectName == "" {
			picked, err := pickProject(cmd, "Select a project to revoke access on", true)
			if err != nil {
				return err
			}
			projectName = picked
		}

		// Prompt for email if not provided
		if revokeEmail == "" {
			vals, err := tui.RunForm([]tui.FormField{
				{Label: fmt.Sprintf("Email to revoke on %q", projectName), Required: true, Validate: tui.ValidateEmail},
			}, []string{""})
			if err != nil {
				return handlePromptError(err, "email is required in non-interactive mode", "Use --email to provide the member address")
			}
			revokeEmail = vals[0]
		}

		if revokeEmail == "" {
			return tui.Error("email is required", nil)
		}

		if err := tui.ConfirmDangerousAction(
			fmt.Sprintf("Revoke access for %s on project %q?", revokeEmail, projectName),
			revokeEmail,
			revokeForce,
		); err != nil {
			return err
		}

		err := tui.RunActionWithSpinner(fmt.Sprintf("Revoking %s from %q...", revokeEmail, projectName), func() error {
			return Application.RevokeAccess(cmd.Context(), projectName, revokeEmail)
		})
		if err != nil {
			return tui.Error("failed to revoke access", err)
		}

		tui.Success("Revoked access for " + revokeEmail + " on project " + projectName)
		tui.Info("Next: run 'envcrypt rotate " + projectName + "' so the old key can't open new secrets.")
		return nil
	},
}

func init() {
	rootCmd.AddCommand(revokeCmd)

	revokeCmd.Flags().StringVar(&revokeProject, "project", "", "Project name")
	revokeCmd.Flags().StringVar(&revokeEmail, "email", "", "Email address of the user")
	revokeCmd.Flags().BoolVar(&revokeForce, "force", false, "Revoke without confirmation prompt")
}
