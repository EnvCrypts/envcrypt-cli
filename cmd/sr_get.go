package cmd

import (
	"github.com/envcrypts/envcrypt-cli/internal/tui"
	"github.com/spf13/cobra"
)

var serviceRoleGetCmd = &cobra.Command{
	Use:   "get [principal]",
	Short: "Show one service role",
	Long: `Show details of a specific service role.

Examples:
  envcrypt service-role get repo:acme/backend:ref:refs/heads/main
  envcrypt service-role get`,
	Args:         cobra.MaximumNArgs(1),
	SilenceUsage: true,

	RunE: func(cmd *cobra.Command, args []string) error {
		var repoPrincipal string
		if len(args) > 0 {
			repoPrincipal = args[0]
		}

		if repoPrincipal == "" {
			picked, err := pickServiceRole(cmd)
			if err != nil {
				return err
			}
			repoPrincipal = picked
		}

		role, err := Application.GetServiceRole(cmd.Context(), repoPrincipal)
		if err != nil {
			return tui.Error("failed to fetch service role", err)
		}

		tui.PrintServiceRoleDetail(role)
		return nil
	},
}

func init() {
	serviceRoleCmd.AddCommand(serviceRoleGetCmd)
}
