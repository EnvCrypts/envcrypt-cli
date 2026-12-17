package cmd

import (
	"fmt"

	"github.com/envcrypts/envcrypt-cli/internal/tui"
	"github.com/spf13/cobra"
)

var srDeleteForce bool

var serviceRoleDeleteCmd = &cobra.Command{
	Use:   "delete [principal]",
	Short: "Delete a service role",
	Long: `Delete a service role and revoke all of its access.

Examples:
  envcrypt service-role delete repo:acme/backend:ref:refs/heads/main
  envcrypt service-role delete --force`,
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

		if err := tui.ConfirmDangerousAction(
			fmt.Sprintf("Are you sure you want to delete service role %q?", role.Name),
			role.Name,
			srDeleteForce,
		); err != nil {
			return err
		}

		if err := Application.DeleteServiceRole(cmd.Context(), role.ID); err != nil {
			return tui.Error("failed to delete service role", err)
		}

		tui.Success(fmt.Sprintf("Service role %q deleted", role.Name))
		return nil
	},
}

func init() {
	serviceRoleCmd.AddCommand(serviceRoleDeleteCmd)
	serviceRoleDeleteCmd.Flags().BoolVar(&srDeleteForce, "force", false, "Delete without confirmation prompt")
}
