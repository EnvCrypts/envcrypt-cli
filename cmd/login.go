package cmd

import (
	"context"

	"github.com/envcrypts/envcrypt-cli/internal/tui"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var loginCmd = &cobra.Command{
	Use:   "login",
	Short: "Authenticate and unlock your EnvCrypt session",
	Long: `Login unlocks your local encryption keys and authorizes access to encrypted environment variables without exposing plaintext secrets.

Examples:
  envcrypt login
  envcrypt login --email user@example.com`,
	SilenceUsage: true,

	RunE: func(cmd *cobra.Command, args []string) error {
		if email == "" {
			email = viper.GetString("user.email")
		}

		vals, err := tui.RunForm([]tui.FormField{
			{Label: "Email", Required: true, Validate: tui.ValidateEmail},
			{Label: "Password", Secret: true, Required: true},
			backendField(),
		}, []string{email})
		if err != nil {
			return handlePromptError(err, "login requires interactive input", "Run in an interactive terminal to enter credentials")
		}
		collectedEmail, password, backendURL := vals[0], vals[1], vals[2]

		if err := applyBackendURL(backendURL); err != nil {
			return err
		}

		err = tui.RunActionWithSpinner("Authenticating...", func() error {
			return Application.Login(context.Background(), collectedEmail, password)
		})
		if err != nil {
			return tui.Error("login failed", err)
		}

		tui.Success("Login successful")
		tui.Info("Next: run 'envcrypt pull' or 'envcrypt run' to use your secrets.")
		return nil
	},
}

func init() {
	rootCmd.AddCommand(loginCmd)
	loginCmd.Flags().StringVarP(&email, "email", "e", "", "Email address")
}
