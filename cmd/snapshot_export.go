package cmd

import (
	"context"
	"fmt"

	"github.com/envcrypts/envcrypt-cli/internal/tui"
	"github.com/spf13/cobra"
)

var snapshotExportFilename string

var snapshotExportCmd = &cobra.Command{
	Use:   "export [project]",
	Short: "Export a project snapshot",
	Long: `Export a complete encrypted snapshot of a project into a single JSON file.

Examples:
  envcrypt snapshot export my-project
  envcrypt snapshot export my-project --file backup.json
  envcrypt snapshot export`,
	Args: cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		projectName := ""
		if len(args) == 1 {
			projectName = args[0]
		}

		if projectName == "" {
			picked, err := pickProject(cmd, "Select a project to export", true)
			if err != nil {
				return err
			}
			projectName = picked
		}

		filename := snapshotExportFilename
		if filename == "" {
			vals, err := tui.RunForm([]tui.FormField{{Label: "Filename to export to", Required: true}}, []string{projectName + ".json"})
			if err != nil {
				return handlePromptError(err, "filename is required in non-interactive mode", "Use --file to provide an export path")
			}
			if len(vals) == 0 || vals[0] == "" {
				return tui.Cancelled()
			}
			filename = vals[0]
		}

		if fileExists(filename) && tui.IsInteractive() {
			if err := tui.ConfirmDangerousAction(fmt.Sprintf("Overwrite %q?", filename), "yes"); err != nil {
				return err
			}
		}

		var absPath string
		err := tui.RunActionWithSpinner("Exporting snapshot...", func() error {
			var exportErr error
			absPath, exportErr = Application.ExportSnapshot(context.Background(), projectName, filename)
			return exportErr
		})

		if err != nil {
			return tui.Error("failed to export snapshot", err)
		}

		tui.Success("Snapshot exported successfully to " + absPath)
		return nil
	},
}

func init() {
	snapshotCmd.AddCommand(snapshotExportCmd)
	snapshotExportCmd.Flags().StringVarP(&snapshotExportFilename, "file", "f", "", "Filename to export the snapshot to")
}
