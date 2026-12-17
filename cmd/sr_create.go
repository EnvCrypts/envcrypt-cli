package cmd

import (
	"cmp"
	"context"
	"fmt"

	"github.com/envcrypts/envcrypt-cli/internal/tui"
	"github.com/spf13/cobra"
)

var serviceRoleCreateCmd = &cobra.Command{
	Use:   "create",
	Short: "Create a new service role",
	Long: `Create a new service role for CI/CD automation.

Examples:
  envcrypt service-role create \
    --repo acme/billing-backend \
    --branch main \
    --name sp-billing-backend
  envcrypt service-role create`,
	SilenceUsage: true,
	RunE: func(cmd *cobra.Command, args []string) error {
		name, _ := cmd.Flags().GetString("name")
		repo, _ := cmd.Flags().GetString("repo")
		branch, _ := cmd.Flags().GetString("branch")

		// Prompt if flags weren't provided
		if name == "" || repo == "" || branch == "" {
			_, defRepo, defBranch, _ := DetectGitContext()

			vals, err := tui.RunForm([]tui.FormField{
				{Label: "Service Role Name", Placeholder: "backend-deploy", Required: true},
				{Label: "Repository", Placeholder: "acme/backend", Required: true, Validate: tui.ValidateRepo},
				{Label: "Branch", Placeholder: "main", Required: true},
			}, []string{name, cmp.Or(repo, defRepo), cmp.Or(branch, defBranch)})
			if err != nil {
				return handlePromptError(err, "name, repo and branch are required in non-interactive mode", "Use --name, --repo and --branch")
			}
			name, repo, branch = vals[0], vals[1], vals[2]
		}

		if err := tui.ValidateRepo(repo); err != nil {
			return tui.Error(fmt.Sprintf("invalid repository %q", repo), err)
		}

		principal := buildRepoPrincipal(repo, branch)
		tui.Info(fmt.Sprintf("Creating service role for principal: %s", principal))

		keyPair, err := Application.CreateServiceRole(context.Background(), name, principal)
		if err != nil {
			return tui.Error("failed to create service role", err)
		}

		tui.PrintServiceRoleSecret(keyPair)
		tui.Info("Next: run 'envcrypt service-role grant' to give it access to an environment.")
		return nil
	},
}

func init() {
	serviceRoleCreateCmd.Flags().String("repo", "", "Repository identifier (e.g. acme/backend)")
	serviceRoleCreateCmd.Flags().String("branch", "", "Branch name (e.g. main)")
	serviceRoleCreateCmd.Flags().String("name", "", "Name of the service role")
	serviceRoleCmd.AddCommand(serviceRoleCreateCmd)
}
