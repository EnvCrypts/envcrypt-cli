package cmd

import (
	"fmt"
	"os"

	cryptoutils "github.com/envcrypts/envcrypt-cli/internal/crypto"
	"github.com/envcrypts/envcrypt-cli/internal/tui"
	"github.com/spf13/cobra"
)

var (
	pullProject string
	pullEnvName string
	pullEnvFile string
	pullYes     bool
)

var pullCmd = &cobra.Command{
	Use:   "pull [project]",
	Short: "Download and decrypt environment variables",
	Long: `Download environment variables from a project and write them to a .env file.
If no project name is provided, the selector defaults to the current git repository name.

Examples:
  envcrypt pull my-project --env prod
  envcrypt pull --project my-project --env dev --env-file .env.local
  envcrypt pull my-project --env prod -y`,
	Args:         cobra.MaximumNArgs(1),
	SilenceUsage: true,

	RunE: func(cmd *cobra.Command, args []string) error {
		projectName := pullProject
		if projectName == "" && len(args) == 1 {
			projectName = args[0]
		}

		// Pick project from list if not provided
		if projectName == "" {
			picked, err := pickProject(cmd, "Select a project to pull from", false)
			if err != nil {
				return err
			}
			projectName = picked
		}

		// Pick env if not provided via flag
		envName := pullEnvName
		if envName == "" {
			picked, err := tui.RunEnvPicker(projectName)
			if err != nil {
				return handlePromptError(err, "environment is required in non-interactive mode", "Use --env to provide the environment")
			}
			envName = picked
		}

		envPath := pullEnvFile
		if envPath == "" {
			envPath = ".env"
		}

		tui.Info("Project: " + projectName)
		tui.Info("Environment: " + envName)

		if fileExists(envPath) && !pullYes {
			if !tui.IsInteractive() {
				return tui.Error("env file already exists", nil, "Use --yes to overwrite")
			}
			if err := tui.ConfirmDangerousAction(fmt.Sprintf("Overwrite %q?", envPath), "yes"); err != nil {
				return err
			}
		}

		var envMap map[string]string
		err := tui.RunActionWithSpinner(
			fmt.Sprintf("Pulling %s/%s...", projectName, envName),
			func() error {
				var e error
				envMap, e = Application.PullEnv(cmd.Context(), projectName, envName)
				return e
			},
		)
		if err != nil {
			return tui.Error("failed to pull environment variables", err)
		}

		tui.PrintEnvSummary(envMap)

		envBytes, err := cryptoutils.EncodeEnv(envMap)
		if err != nil {
			return tui.Error("failed to encode env file", err)
		}

		if err := os.WriteFile(envPath, envBytes, 0600); err != nil {
			return tui.Error(
				"failed to write env file",
				fmt.Errorf("could not write to %q: %w", envPath, err))
		}

		tui.Success(fmt.Sprintf("Pulled %s/%s → %s", projectName, envName, envPath))
		warnIfNotIgnored(envPath)
		tui.Info("Next: run 'envcrypt run ...' to inject secrets at runtime.")
		return nil
	},
}

func init() {
	rootCmd.AddCommand(pullCmd)

	pullCmd.Flags().StringVar(&pullProject, "project", "", "Project name")
	pullCmd.Flags().StringVar(&pullEnvName, "env", "", "Environment name (dev, staging, prod)")
	pullCmd.Flags().StringVarP(&pullEnvFile, "env-file", "e", "", "Path to write .env file (default: ./.env)")
	pullCmd.Flags().BoolVarP(&pullYes, "yes", "y", false, "Skip confirmation when overwriting .env file")
}
