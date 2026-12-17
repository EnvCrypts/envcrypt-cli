package cmd

import (
	"github.com/envcrypts/envcrypt-cli/internal/config"
	"github.com/envcrypts/envcrypt-cli/internal/tui"
	"github.com/spf13/cobra"
)

var email string

var registerCmd = &cobra.Command{
	Use:   "register",
	Short: "Create a new EnvCrypt user and cryptographic identity",
	Long: `Register creates a local encryption key pair and associates it with your EnvCrypt account using end-to-end encryption.

Examples:
  envcrypt register --email user@example.com`,
	SilenceUsage: true,

	RunE: func(cmd *cobra.Command, args []string) error {
		fields := []tui.FormField{{Label: "Email", Required: true, Validate: tui.ValidateEmail}}
		fields = append(fields, tui.PasswordFields("Password")...)
		fields = append(fields, backendField())

		vals, err := tui.RunForm(fields, []string{email})
		if err != nil {
			return handlePromptError(err, "registration requires interactive input", "Run in an interactive terminal to enter account details")
		}
		collectedEmail, password, backendURL := vals[0], vals[1], vals[3]

		if err := applyBackendURL(backendURL); err != nil {
			return err
		}

		var keypair *config.KeyPair
		err = tui.RunActionWithSpinner("Registering account...", func() error {
			var regErr error
			keypair, regErr = Application.Register(cmd.Context(), collectedEmail, password)
			return regErr
		})
		if keypair == nil {
			return tui.Error("Registration failed", err)
		}

		tui.PrintRecoveryKey(keypair.RecoveryKey)
		if err != nil {
			return tui.Error("your account was created, but this device could not be set up", err, "Run 'envcrypt login' to try again")
		}

		tui.Success("Registration successful, you are logged in as " + collectedEmail)
		tui.Info("Next: run 'envcrypt create' to make your first project.")
		return nil
	},
}

func init() {
	rootCmd.AddCommand(registerCmd)
	registerCmd.Flags().StringVarP(&email, "email", "e", "", "Email address")
}
