package cmd

import (
	"regexp"
	"strings"
	"time"

	"github.com/go-faster/errors"
	"github.com/pietro-a/etgsearch/internal/config"
	"github.com/pietro-a/etgsearch/internal/msg"
	"github.com/pietro-a/etgsearch/internal/render"
	"github.com/pietro-a/etgsearch/pkg/etgerr"
	"github.com/pietro-a/etgsearch/pkg/telegram/search"
	"github.com/pietro-a/etgsearch/pkg/telegram/search/sort"
	"github.com/spf13/cobra"
)

const (
	dateTpl = `^[0-9]{4}-[01][0-9]-[0-3][0-9]$`
)

var (
	reDate = regexp.MustCompile(dateTpl)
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

		logger := newTextLogger()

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

		var fromDate, toDate *time.Time

		fromDateStr, err := cmd.Flags().GetString("from")
		if err != nil {
			return err
		}
		if fromDateStr != "" {
			if !reDate.MatchString(fromDateStr) {
				return etgerr.ErrInvalidDateFormat
			}
			fromDate = new(time.Time)
			*fromDate, err = time.Parse(time.DateOnly, fromDateStr)
			if err != nil {
				return err
			}
		}

		toDateStr, err := cmd.Flags().GetString("to")
		if err != nil {
			return err
		}
		if toDateStr != "" {
			if !reDate.MatchString(toDateStr) {
				return etgerr.ErrInvalidDateFormat
			}
			toDate = new(time.Time)
			*toDate, err = time.Parse(time.DateOnly, toDateStr)
			if err != nil {
				return err
			}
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
			FromDate:       fromDate,
			ToDate:         toDate,
		}
		msgList, err := search.Search(searchData, sessionName, true, logger)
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
	searchCmd.Flags().StringSlice("media", []string{}, "filter by media types: \"photo\", \"image\", \"video\", \"audio\", \"voice\", and \"document\"")
	searchCmd.Flags().String("media-mode", "exclude", "media filter mode: \"include\" or \"exclude\"")
	searchCmd.Flags().String("from", "", "get messages from date, YYYY-MM-DD")
	searchCmd.Flags().String("to", "", "get messages to date, YYYY-MM-DD")
	searchCmd.Flags().Int("page-size", render.DefaultPageSize, "page size")
}
