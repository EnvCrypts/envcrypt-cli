package cmd

import (
	"context"
	"fmt"
	"path"

	"github.com/envcrypts/envcrypt-cli/internal/tui"
	"github.com/spf13/cobra"
)

var createCmd = &cobra.Command{
	Use:   "create [project]",
	Short: "Create a new project",
	Long: `Create a new encrypted project.
If no project name is provided, it defaults to the current git repository name.

Examples:
  envcrypt create my-project
  envcrypt create`,
	Args:         cobra.MaximumNArgs(1),
	SilenceUsage: true,

	RunE: func(cmd *cobra.Command, args []string) error {
		projectName := ""
		if len(args) == 1 {
			projectName = args[0]
		}

		// Prompt for project name if not provided
		if projectName == "" {
			defaultProject := ""
			repo, errGit := getRepoFromGit()
			if errGit == nil && repo != "" {
				defaultProject = path.Base(repo)
			}

			vals, err := tui.RunForm([]tui.FormField{
				{Label: "Project Name", Required: true, Validate: tui.ValidateProjectName},
			}, []string{defaultProject})
			if err != nil {
				return handlePromptError(err, "project name is required in non-interactive mode", "Pass a project name as an argument")
			}
			projectName = vals[0]
		}

		if err := tui.ValidateProjectName(projectName); err != nil {
			return tui.Error("invalid project name", err)
		}

		err := tui.RunActionWithSpinner(fmt.Sprintf("Creating project %q...", projectName), func() error {
			return Application.CreateProject(context.Background(), projectName)
		})
		if err != nil {
			return tui.Error(fmt.Sprintf("failed to create project %q", projectName), err)
		}

		tui.Success(fmt.Sprintf("Project %q created", projectName))
		tui.Info("Next: run 'envcrypt push --env dev --env-file .env' to add secrets.")
		return nil
	},
}

func init() {
	rootCmd.AddCommand(createCmd)
}
