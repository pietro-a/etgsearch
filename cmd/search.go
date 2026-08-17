package cmd

import (
	"strings"

	"github.com/go-faster/errors"
	"github.com/pietro-a/etgsearch/internal/msg"
	"github.com/pietro-a/etgsearch/pkg/config"
	"github.com/pietro-a/etgsearch/pkg/etgerr"
	"github.com/pietro-a/etgsearch/pkg/render"
	"github.com/pietro-a/etgsearch/pkg/telegram/search"
	"github.com/pietro-a/etgsearch/pkg/telegram/search/sort"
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

		of, err := cmd.Flags().GetString("output")
		if err != nil {
			return err
		}
		of = strings.ToLower(of)
		switch of {
		case "plain":
		case "json":
		default:
			return etgerr.ErrUnsupportedOutputFormat
		}

		sortingStr, err := cmd.Flags().GetString("sort")
		if err != nil {
			return err
		}
		sorting, err := sort.NewSortingType(sortingStr)
		if err != nil {
			return err
		}
		orderStr, err := cmd.Flags().GetString("order")
		if err != nil {
			return err
		}
		order, err := sort.NewSortingOrderType(orderStr)
		if err != nil {
			return err
		}

		pageSize, err := cmd.Flags().GetInt("page-size")
		if err != nil || pageSize <= 0 {
			return errors.Wrap(err, etgerr.ErrInvalidPageSize.Error())
		}

		blacklist, err := cmd.Flags().GetStringSlice("blacklist")
		if err != nil {
			return err
		}
		mediaFilterStr, err := cmd.Flags().GetStringSlice("media")
		if err != nil {
			return err
		}
		mediaFilter := make([]msg.MediaType, 0, len(mediaFilterStr))
		for _, ms := range mediaFilterStr {
			m, err := msg.NewMediaType(ms)
			if err != nil {
				return err
			}
			mediaFilter = append(mediaFilter, m)
		}
		var mediaFilterInc bool
		mediaFilterIncStr, err := cmd.Flags().GetString("media-mode")
		if err != nil {
			return err
		}
		switch mediaFilterIncStr {
		case "include":
			mediaFilterInc = true
		case "exclude":
			mediaFilterInc = false
		default:
			return etgerr.ErrUnsupportedMediaFilterMode
		}
		searchData := &search.SearchData{
			Hashtag:        args,
			Blacklist:      blacklist,
			MediaFilter:    mediaFilter,
			MediaFilterInc: mediaFilterInc,
		}
		msgList, err := search.Search(searchData, sessionName, logger)
		if err != nil {
			return err
		}

		sort.SortMessages(msgList, sorting, order)

		switch strings.ToLower(of) {
		case "plain":
			render.RenderAsMessageList(msgList, pageSize)
		case "json":
			if err := render.RenderAsJSON(msgList); err != nil {
				return errors.Wrap(err, etgerr.ErrOutput.Error())
			}
		}

		return nil
	},
}

func init() {
	rootCmd.AddCommand(searchCmd)
	searchCmd.Flags().StringP("output", "o", "plain", "output format: \"plain\", or \"json\"")
	searchCmd.Flags().StringP("sort", "s", "date", "sorting: \"date\", \"views\", or \"forwards\"")
	searchCmd.Flags().String("order", "asc", "sorting order: \"asc\" or \"desc\"")
	searchCmd.Flags().StringSlice("blacklist", []string{}, "blacklist channels")
	searchCmd.Flags().StringSlice("media", []string{}, "filter media types: \"photo\", \"image\", \"video\", \"audio\", \"voice\", and \"document\"")
	searchCmd.Flags().String("media-mode", "include", "media filter mode: \"include\" or \"exclude\"")
	searchCmd.Flags().Int("page-size", render.DefaultPageSize, "page size")
}
