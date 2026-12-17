package cmd

import (
	"fmt"

	"github.com/envcrypts/envcrypt-cli/internal/tui"
	"github.com/spf13/cobra"
)

var (
	grantProject string
	grantEmail   string
)

var grantCmd = &cobra.Command{
	Use:   "grant [project]",
	Short: "Grant a user's access to a project",
	Long: `Grant or restore a user's access to a project without re-adding the member.

Examples:
  envcrypt grant my-project --email user@example.com
  envcrypt grant`,
	Args:         cobra.MaximumNArgs(1),
	SilenceUsage: true,

	RunE: func(cmd *cobra.Command, args []string) error {
		projectName := grantProject
		if projectName == "" && len(args) == 1 {
			projectName = args[0]
		}

		if projectName == "" {
			picked, err := pickProject(cmd, "Select a project to grant access on", true)
			if err != nil {
				return err
			}
			projectName = picked
		}

		if grantEmail == "" {
			vals, err := tui.RunForm([]tui.FormField{
				{Label: fmt.Sprintf("Email to grant on %q", projectName), Required: true, Validate: tui.ValidateEmail},
			}, []string{""})
			if err != nil {
				return handlePromptError(err, "email is required in non-interactive mode", "Use --email to provide the member address")
			}
			grantEmail = vals[0]
		}

		if grantEmail == "" {
			return tui.Error("email is required", nil)
		}

		err := tui.RunActionWithSpinner(fmt.Sprintf("Granting %s access to %q...", grantEmail, projectName), func() error {
			return Application.GiveAccess(cmd.Context(), projectName, grantEmail)
		})
		if err != nil {
			return tui.Error("failed to grant access", err)
		}

		tui.Success("Granted access for " + grantEmail + " on project " + projectName)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(grantCmd)

	grantCmd.Flags().StringVar(&grantProject, "project", "", "Project name")
	grantCmd.Flags().StringVar(&grantEmail, "email", "", "Email address of the user")
}
