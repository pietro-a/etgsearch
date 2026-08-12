package cmd

import (
	"strings"

	"github.com/go-faster/errors"
	"github.com/pietro-a/etgsearch/pkg/config"
	"github.com/pietro-a/etgsearch/pkg/etgerr"
	"github.com/pietro-a/etgsearch/pkg/render"
	"github.com/pietro-a/etgsearch/pkg/telegram/search"
	"github.com/spf13/cobra"
)

var searchCmd = &cobra.Command{
	Use:   "search <hashtag1> [<hashtag2> ...]",
	Short: "Search Telegram channels",
	Args:  cobra.MinimumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		if len(args) == 0 {
			return nil
		}

		if err := config.GetConfig().Validate(); err != nil {
			return err
		}

		pageSize, err := cmd.Flags().GetInt("page-size")
		if err != nil || pageSize <= 0 {
			return errors.Wrap(err, etgerr.ErrInvalidPageSize.Error())
		}
		searchData := &search.SearchData{
			Hashtag: args,
		}
		msgList, err := search.Search(searchData, sessionName, logger)
		if err != nil {
			return err
		}

		of, err := cmd.Flags().GetString("output")
		if err != nil {
			return err
		}
		switch strings.ToLower(of) {
		case "plain":
			render.RenderAsMessageList(msgList, pageSize)
		case "json":
			if err := render.RenderAsJSON(msgList); err != nil {
				return errors.Wrap(err, etgerr.ErrOutput.Error())
			}
		default:
			return etgerr.ErrUnsupportedOutputFormat
		}

		return nil
	},
}

func init() {
	rootCmd.AddCommand(searchCmd)
	searchCmd.Flags().StringP("output", "o", "plain", "output format, \"plain\" and \"json\" are now supported")
	searchCmd.Flags().Int("page-size", render.DefaultPageSize, "page size")
}
