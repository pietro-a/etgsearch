package cmd

import (
	"github.com/pietro-a/etgsearch/pkg/config"
	"github.com/spf13/cobra"
)

var serviceCmd = &cobra.Command{
	Use:   "service",
	Short: "Run REST service",
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := config.GetConfig().Validate(); err != nil {
			return err
		}

		return nil
	},
}

func init() {
	rootCmd.AddCommand(serviceCmd)
}
