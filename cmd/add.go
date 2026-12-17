package cmd

import (
	"fmt"

	"github.com/envcrypts/envcrypt-cli/internal/tui"
	"github.com/spf13/cobra"
)

var (
	addProject string
	addEmail   string
)

var addCmd = &cobra.Command{
	Use:   "add [project]",
	Short: "Add a user to a project",
	Long: `Add a user to a project.

Examples:
  envcrypt add my-project --email user@example.com
  envcrypt add`,
	Args:         cobra.MaximumNArgs(1),
	SilenceUsage: true,

	RunE: func(cmd *cobra.Command, args []string) error {
		projectName := addProject
		if projectName == "" && len(args) == 1 {
			projectName = args[0]
		}

		// Pick project from list if not provided
		if projectName == "" {
			picked, err := pickProject(cmd, "Select a project", true)
			if err != nil {
				return err
			}
			projectName = picked
		}

		// Prompt for email if not provided
		if addEmail == "" {
			vals, err := tui.RunForm([]tui.FormField{
				{Label: fmt.Sprintf("Member Email for %q", projectName), Required: true, Validate: tui.ValidateEmail},
			}, []string{""})
			if err != nil {
				return handlePromptError(err, "email is required in non-interactive mode", "Use --email to provide the member address")
			}
			addEmail = vals[0]
		}

		if addEmail == "" {
			return tui.Error("email is required", nil)
		}

		err := tui.RunActionWithSpinner(fmt.Sprintf("Adding %s to %q...", addEmail, projectName), func() error {
			return Application.AddUserToProject(cmd.Context(), addEmail, projectName)
		})
		if err != nil {
			return tui.Error("failed to add member", err)
		}

		tui.Success("Added " + addEmail + " to project " + projectName)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(addCmd)

	addCmd.Flags().StringVar(&addProject, "project", "", "Project name")
	addCmd.Flags().StringVar(&addEmail, "email", "", "Email address of the user to add")
}
