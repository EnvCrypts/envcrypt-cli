package cmd

import (
	"fmt"

	"github.com/envcrypts/envcrypt-cli/internal/tui"
	"github.com/spf13/cobra"
)

var serviceRoleGrantCmd = &cobra.Command{
	Use:   "grant",
	Short: "Grant CI access to a project/env",
	Long: `Grant a service role access to a specific project environment.

Examples:
  envcrypt service-role grant \
    --service-role repo:acme/billing-backend:ref:refs/heads/main \
    --project billing-service \
    --env prod
  envcrypt service-role grant`,
	SilenceUsage: true,

	RunE: func(cmd *cobra.Command, args []string) error {
		roleName, _ := cmd.Flags().GetString("service-role")
		project, _ := cmd.Flags().GetString("project")
		env, _ := cmd.Flags().GetString("env")

		// Prompt for service role if not provided
		if roleName == "" {
			picked, err := pickServiceRole(cmd)
			if err != nil {
				return err
			}
			roleName = picked
		}

		// Pick project from admin-only list if not provided
		if project == "" {
			picked, err := pickProject(cmd, "Select a project (admin only)", true)
			if err != nil {
				return err
			}
			project = picked
		}

		// Pick env if not provided
		if env == "" {
			picked, err := tui.RunEnvPicker(project)
			if err != nil {
				return handlePromptError(err, "environment is required in non-interactive mode", "Use --env to provide the environment")
			}
			env = picked
		}

		if err := Application.DelegateAccess(cmd.Context(), roleName, project, env); err != nil {
			return tui.Error("failed to grant access", err)
		}

		tui.Success(fmt.Sprintf("Granted %s/%s access to service role %q", project, env, roleName))
		return nil
	},
}

func init() {
	serviceRoleGrantCmd.Flags().String("service-role", "", "Service role principal (e.g. repo:acme/backend:ref:refs/heads/main)")
	serviceRoleGrantCmd.Flags().String("project", "", "Project name")
	serviceRoleGrantCmd.Flags().String("env", "", "Environment name")
	serviceRoleCmd.AddCommand(serviceRoleGrantCmd)
}
