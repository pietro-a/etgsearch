package cmd

import (
	"fmt"
	"log/slog"
	"os"

	"github.com/pietro-a/etgsearch/internal/config"
	"github.com/pietro-a/etgsearch/internal/version"
	"github.com/spf13/cobra"
)

const (
	sessionName = "session"
)

func newTextLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{
		AddSource: false,
		Level:     slog.LevelError,
	}))
}

func newJSONLogger() *slog.Logger {
	return slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		AddSource: true,
	}))
}

var rootCmd = &cobra.Command{
	Use:           "etgsearch",
	Short:         "Extended Telegram search",
	Version:       version.GetVersion(),
	SilenceErrors: true,

	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		return config.LoadConfig(cmd.Flags())
	},
	RunE: func(cmd *cobra.Command, args []string) error {
		return cmd.Help()
	},
}

func init() {
	rootCmd.PersistentFlags().String("config", "", "path to configuration file")
	rootCmd.PersistentFlags().Int("app-id", 0, "app id")
	rootCmd.PersistentFlags().String("app-hash", "", "app hash")
	rootCmd.PersistentFlags().String("auth-type", "qr", "auth mechanism, \"qr\" and \"login\" are now supported")
}

func Execute() {
	err := rootCmd.Execute()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
