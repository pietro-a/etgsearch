package cmd

import (
	"context"

	"github.com/pietro-a/etgsearch/internal/config"
	"github.com/pietro-a/etgsearch/pkg/telegram"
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
		tg := telegram.New(sessionName, context.Background(), logger)
		if err := tg.Auth(nil); err != nil {
			return err
		}

		return nil
	},
}

func init() {
	rootCmd.AddCommand(loginCmd)
}
