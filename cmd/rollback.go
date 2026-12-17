package cmd

import (
	"fmt"

	cryptoutils "github.com/envcrypts/envcrypt-cli/internal/crypto"
	"github.com/envcrypts/envcrypt-cli/internal/tui"
	"github.com/spf13/cobra"
)

var (
	rollbackProject string
	rollbackEnv     string
	rollbackVer     int
	rollbackForce   bool
)

var rollbackCmd = &cobra.Command{
	Use:   "rollback [version]",
	Short: "Rollback to a previous version of an environment",
	Long: `Rollback an environment to a specific version.

This command will create a new version that is an exact copy of the specified previous version.
You will see a diff of the changes before confirming the rollback unless --force is used.

Examples:
  envcrypt rollback 3 --project my-project --env prod
  envcrypt rollback --project my-project --env dev --force
  envcrypt rollback`,
	Args: cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		projectName := rollbackProject
		envName := rollbackEnv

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

		currentVersion := versions[0]
		target := rollbackVer

		// Resolve target version from arg, flag, or picker
		if len(args) > 0 {
			target, err = parseVersion(args[0])
		} else if target == 0 {
			if len(versions) == 1 {
				return tui.Error("no previous versions to rollback to", nil)
			}
			target, err = pickVersion(
				fmt.Sprintf("Rollback %s/%s  (current: v%d)", projectName, envName, currentVersion.Version),
				versions[1:], currentVersion.Version,
			)
		}
		if err != nil {
			return err
		}

		if target == int(currentVersion.Version) {
			tui.Warn(fmt.Sprintf("Environment is already at version %d.", target))
			return nil
		}

		targetMap, err := findVersion(versions, target)
		if err != nil {
			return err
		}

		// Show diff
		diff := cryptoutils.DiffEnvVersions(currentVersion.Env, targetMap)
		tui.Spacer()
		tui.Info(fmt.Sprintf("Rolling back %s/%s from v%d → v%d", projectName, envName, currentVersion.Version, target))
		if currentVersion.Err != nil {
			tui.Warn("The current version can't be read, so every key below shows up as added")
		}
		tui.Spacer()
		tui.RenderDiff(diff, currentVersion.Env, targetMap, showSecrets)

		// Confirm
		if err := tui.ConfirmDangerousAction(
			fmt.Sprintf("Rollback %s/%s to v%d?", projectName, envName, target),
			"rollback",
			rollbackForce,
		); err != nil {
			return err
		}

		// Execute
		var newVersion int32
		err = tui.RunActionWithSpinner(
			fmt.Sprintf("Rolling back to v%d...", target),
			func() error {
				targetVersion := int32(target)
				var e error
				newVersion, e = Application.RollbackEnv(cmd.Context(), projectName, envName, &targetVersion)
				return e
			},
		)
		if err != nil {
			return tui.Error("rollback failed", err)
		}

		tui.Success(fmt.Sprintf("Rolled back %s/%s to v%d%s", projectName, envName, target, versionSuffix(newVersion)))
		return nil
	},
}

func init() {
	rootCmd.AddCommand(rollbackCmd)

	rollbackCmd.Flags().StringVarP(&rollbackProject, "project", "p", "", "Project name")
	rollbackCmd.Flags().StringVarP(&rollbackEnv, "env", "e", "", "Environment name")
	rollbackCmd.Flags().IntVarP(&rollbackVer, "version", "v", 0, "Version to rollback to")
	rollbackCmd.Flags().BoolVar(&rollbackForce, "force", false, "Skip confirmation prompt")
	rollbackCmd.Flags().BoolVar(&showSecrets, "show-secrets", false, "Show actual secret values in diff output")
}
