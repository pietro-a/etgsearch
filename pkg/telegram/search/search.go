package search

import (
	"context"
	"log/slog"
	"maps"
	"strings"
	"time"

	"github.com/gotd/td/tg"
	"github.com/gotd/td/tgerr"
	"github.com/pietro-a/etgsearch/internal/msg"
	msg_search "github.com/pietro-a/etgsearch/internal/msg/search"
	"github.com/pietro-a/etgsearch/pkg/telegram"
	"github.com/pietro-a/etgsearch/pkg/telegram/search/dedup"
	"github.com/pietro-a/etgsearch/pkg/telegram/search/filter"
)

const (
	defaultLimit = 50 // Internal search limit, 0 for default value
)

// SearchData contains the parameters used to search and filter Telegram messages.
type SearchData struct {
	Hashtag        []string
	Blacklist      []string
	MediaFilter    []msg.MediaType
	MediaFilterInc bool
	FromDate       *time.Time
	ToDate         *time.Time
}

type telegramSearchAPI interface {
	ChannelsSearchPosts(context.Context, *tg.ChannelsSearchPostsRequest) (tg.MessagesMessagesClass, error)
	ChannelsGetMessages(context.Context, *tg.ChannelsGetMessagesRequest) (tg.MessagesMessagesClass, error)
}

// Search searches Telegram channels according to the specified search parameters.
func Search(searchData *SearchData, sessionName string, needAuth bool, logger *slog.Logger) ([]*msg.Message, error) {
	if searchData == nil {
		return nil, nil
	}

	telegram := telegram.New(sessionName, context.Background(), logger)
	var msgList []*msg.Message

	var err error
	switch needAuth {
	case true:
		err = telegram.RunWithAuth(nil, func(ctx context.Context) error {
			var err error
			msgList, err = search(ctx, telegram.TelegramAPI(), searchData, logger)
			return err
		})
	case false:
		err = telegram.Run(func(ctx context.Context) error {
			var err error
			msgList, err = search(ctx, telegram.TelegramAPI(), searchData, logger)
			return err
		})
	}

	if err != nil {
		return nil, err
	}

	return msgList, nil
}

func search(ctx context.Context, api telegramSearchAPI, searchData *SearchData, logger *slog.Logger) ([]*msg.Message, error) {
	msgList := make([]*msg.Message, 0, 1000)

	channels := make(map[int64]*msg.Peer)
	users := make(map[int64]*msg.Peer)
	for _, hashtag := range searchData.Hashtag {
		reqSearch := new(tg.ChannelsSearchPostsRequest)
		reqSearch.Limit = defaultLimit
		reqSearch.OffsetPeer = &tg.InputPeerEmpty{}
		reqSearch.SetHashtag(strings.TrimPrefix(strings.ToLower(hashtag), "#"))

		for {
			res, err := api.ChannelsSearchPosts(ctx, reqSearch)
			if flood, err := tgerr.FloodWait(ctx, err); err != nil {
				if flood {
					continue
				}
				return nil, err
			}

			page, err := msg_search.NewSearchPage(res, logger)
			if err != nil {
				return nil, err
			}

			if len(page.Messages) > 0 {
				msgList = append(msgList, page.Messages...)
			}

			if len(page.Channels) > 0 {
				maps.Copy(channels, page.Channels)
			}

			if len(page.Users) > 0 {
				maps.Copy(users, page.Users)
			}

			if page.SearchFlood != nil {
				logger.Warn("search flood", "data", page.SearchFlood)
			}

			if page.Cursor == nil {
				break
			}

			if searchData.FromDate != nil &&
				len(page.Messages) > 0 &&
				page.Messages[len(page.Messages)-1].Date.Before(*searchData.FromDate) {
				break
			}

			reqSearch.OffsetRate = page.Cursor.OffsetRate
			reqSearch.OffsetPeer = page.Cursor.OffsetPeer
			reqSearch.OffsetID = page.Cursor.OffsetId
		}
	}

	for i, m := range msgList {
		channel, ok := channels[m.ChannelID]
		if !ok {
			continue
		}
		msgList[i].Channel = channel

		if m.Media != nil && len(*m.Media) > 0 && (*m.Media)[0].Type == msg.MediaPhoto && m.GroupedID != 0 {
			photos, err := getPhotos(ctx, api, m.ID, m.GroupedID, m.ChannelID, channel.AccessHash)
			if err != nil {
				return nil, err
			}
			if photos != nil {
				msgList[i].Media = photos
			}
		}
	}
	msgList = dedup.DedupMessages(msgList)

	dateFilter := filter.NewDateFilter(searchData.FromDate, searchData.ToDate)
	msgList = filter.FilterMessages(msgList, dateFilter)

	blacklistFilter := filter.NewBlacklistFilter(searchData.Blacklist, channels)
	msgList = filter.FilterMessages(msgList, blacklistFilter)

	mediaFilter := filter.NewMediaFilter(searchData.MediaFilter, searchData.MediaFilterInc)
	msgList = filter.FilterMessages(msgList, mediaFilter)

	return msgList, nil
}
