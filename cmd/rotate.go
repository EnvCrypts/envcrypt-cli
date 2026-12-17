package cmd

import (
	"errors"
	"fmt"
	"net/http"

	"github.com/envcrypts/envcrypt-cli/internal/client"
	"github.com/envcrypts/envcrypt-cli/internal/tui"
	"github.com/spf13/cobra"
)

var (
	rotateForce bool
)

var rotateCmd = &cobra.Command{
	Use:   "rotate [project]",
	Short: "Rotate a project's Root Key (PRK) and rewrap Data Encryption Keys (DEKs)",
	Long: `Performs a client-side rotation of the Project Root Key (PRK) without exposing plaintext keys to the server.

Use --force to skip the confirmation prompt.

Examples:
  envcrypt rotate my-project
  envcrypt rotate --force
  envcrypt rotate`,
	Args:         cobra.MaximumNArgs(1),
	SilenceUsage: true,

	RunE: func(cmd *cobra.Command, args []string) error {
		projectName := ""
		if len(args) == 1 {
			projectName = args[0]
		}

		// Pick project from list if not provided
		if projectName == "" {
			picked, err := pickProject(cmd, "Select a project to rotate its PRK", true)
			if err != nil {
				return err
			}
			projectName = picked
		}

		if err := tui.ConfirmDangerousAction(fmt.Sprintf("Rotate PRK for project %q?", projectName), "yes", rotateForce); err != nil {
			return err
		}

		var newVersion int32

		err := tui.RunActionWithSpinner(fmt.Sprintf("Rotating PRK for project %q...", projectName), func() error {
			var rotateErr error
			newVersion, rotateErr = Application.RotatePRK(cmd.Context(), projectName)

			var httpErr *client.HTTPError
			if errors.As(rotateErr, &httpErr) && httpErr.Status == http.StatusConflict {
				newVersion, rotateErr = Application.RotatePRK(cmd.Context(), projectName)
			}
			return rotateErr
		})

		if err != nil {
			return tui.Error(fmt.Sprintf("failed to rotate PRK for project %q", projectName), err)
		}

		tui.Success(fmt.Sprintf("Successfully rotated PRK for project %q (New Version: %d)", projectName, newVersion))
		return nil
	},
}

func init() {
	rootCmd.AddCommand(rotateCmd)
	rotateCmd.Flags().BoolVar(&rotateForce, "force", false, "Skip confirmation prompt")
}
