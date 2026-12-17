package cmd

import (
	"context"

	"github.com/envcrypts/envcrypt-cli/internal/tui"
	"github.com/spf13/cobra"
)

var logoutCmd = &cobra.Command{
	Use:   "logout",
	Short: "Lock your EnvCrypt session",
	Long: `Logout securely ends your EnvCrypt session by removing your private
key from the system keyring and clearing local authentication state.

Encrypted environment variables cannot be accessed again without
re-authenticating.

Examples:
  envcrypt logout`,
	SilenceUsage: true,

	RunE: func(cmd *cobra.Command, args []string) error {
		var revoked bool
		err := tui.RunActionWithSpinner("Logging out...", func() error {
			var logoutErr error
			revoked, logoutErr = Application.Logout(context.Background())
			return logoutErr
		})

		if err != nil {
			return tui.Error("logout failed", err)
		}

		tui.Success("Logged out successfully")
		if !revoked {
			tui.Warn("The server could not be reached, so your session there stays valid until it expires")
		}
		return nil
	},
}

func init() {
	rootCmd.AddCommand(logoutCmd)
}
