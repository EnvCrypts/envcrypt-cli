package cmd

import (
	cryptoutils "github.com/envcrypts/envcrypt-cli/internal/crypto"
	"github.com/envcrypts/envcrypt-cli/internal/tui"
	"github.com/spf13/cobra"
)

var (
	diffProject string
	diffEnv     string
	showSecrets bool
)

var diffCmd = &cobra.Command{
	Use:   "diff [old_version] [new_version]",
	Short: "Diff two environment versions",
	Long: `Compare two versions of an environment configuration.

If version numbers are not provided, an interactive prompt will allow you to select the versions to compare.
If only one is provided, it is compared with the current version.

Use --show-secrets to reveal the actual values in the diff output.

Examples:
  envcrypt diff 1 3 --project my-project --env prod
  envcrypt diff --project my-project --env dev --show-secrets
  envcrypt diff`,
	Args: cobra.MaximumNArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		projectName := diffProject
		envName := diffEnv

		// Pick project from list if not provided
		if projectName == "" {
			picked, err := pickProject(cmd, "Select a project", false)
			if err != nil {
				return err
			}
			projectName = picked
		}

		// Pick env if not provided via flag
		if envName == "" {
			picked, err := tui.RunEnvPicker(projectName)
			if err != nil {
				return handlePromptError(err, "environment is required in non-interactive mode", "Use --env to provide the environment")
			}
			envName = picked
		}

		versions, err := loadVersions(cmd, projectName, envName)
		if err != nil {
			return err
		}

		current := versions[0].Version
		oldVer, newVer := 0, int(current)

		if len(args) > 0 {
			oldVer, err = parseVersion(args[0])
			if err == nil && len(args) == 2 {
				newVer, err = parseVersion(args[1])
			}
		} else {
			oldVer, err = pickVersion("Base version (old)", versions, current)
			if err == nil {
				newVer, err = pickVersion("Target version (new)", versions, current)
			}
		}
		if err != nil {
			return err
		}

		oldMap, err := findVersion(versions, oldVer)
		if err != nil {
			return err
		}
		newMap, err := findVersion(versions, newVer)
		if err != nil {
			return err
		}

		diff := cryptoutils.DiffEnvVersions(oldMap, newMap)
		tui.RenderDiff(diff, oldMap, newMap, showSecrets)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(diffCmd)

	diffCmd.Flags().StringVarP(&diffProject, "project", "p", "", "Project name")
	diffCmd.Flags().StringVarP(&diffEnv, "env", "e", "", "Environment name")
	diffCmd.Flags().BoolVar(&showSecrets, "show-secrets", false, "Show actual secret values in diff output")
}
