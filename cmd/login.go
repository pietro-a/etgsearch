package cmd

import (
	"github.com/pietro-a/etgsearch/pkg/config"
	"github.com/pietro-a/etgsearch/pkg/telegram/login"
	"github.com/spf13/cobra"
)

var loginCmd = &cobra.Command{
	Use:   "login",
	Short: "Create Telegram login session",
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := config.GetConfig().Validate(); err != nil {
			return err
		}

		logger := newTextLogger()
		login.Login(sessionName, logger)

		return nil
	},
}

func init() {
	rootCmd.AddCommand(loginCmd)
}
