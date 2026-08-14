package search

import (
	"context"
	"log/slog"
	"maps"
	"slices"
	"strings"

	"github.com/gotd/td/tg"
	"github.com/gotd/td/tgerr"
	"github.com/pietro-a/etgsearch/internal/msg"
	"github.com/pietro-a/etgsearch/pkg/telegram"
	"github.com/pietro-a/etgsearch/pkg/telegram/search/dedup"
)

const (
	DefaultLimit = 50 // Internal search limit, 0 for default value
)

type SearchData struct {
	Hashtag []string
}

type telegramAPI interface {
	ChannelsSearchPosts(
		context.Context,
		*tg.ChannelsSearchPostsRequest,
	) (tg.MessagesMessagesClass, error)
}

func Search(searchData *SearchData, sessionName string, logger *slog.Logger) ([]*msg.Message, error) {
	telegram := telegram.New(sessionName, context.Background(), logger)
	var msgList []*msg.Message

	err := telegram.Run(func(ctx context.Context) error {
		var err error
		msgList, err = search(ctx, telegram.TelegramAPI(), searchData, logger)
		return err
	})

	if err != nil {
		return nil, err
	}

	return msgList, nil
}

func search(ctx context.Context, api telegramAPI, searchData *SearchData, logger *slog.Logger) ([]*msg.Message, error) {
	msgList := make([]*msg.Message, 0, 1000)

	channels := make(map[int64]*msg.Peer)
	users := make(map[int64]*msg.Peer)
	for _, hashtag := range searchData.Hashtag {
		req := new(tg.ChannelsSearchPostsRequest)
		req.Limit = DefaultLimit
		req.OffsetPeer = &tg.InputPeerEmpty{}
		req.SetHashtag(strings.TrimLeft(hashtag, "#"))

		for {
			res, err := api.ChannelsSearchPosts(ctx, req)
			if flood, err := tgerr.FloodWait(ctx, err); err != nil {
				if flood {
					continue
				}
				return nil, err
			}

			page, err := msg.NewPage(res, logger)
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

			req.OffsetRate = page.Cursor.OffsetRate
			req.OffsetPeer = page.Cursor.OffsetPeer
			req.OffsetID = page.Cursor.OffsetId
		}
	}

	for i := range msgList {
		if channel, ok := channels[msgList[i].ChannelID]; ok {
			msgList[i].Channel = channel
		}
	}
	msgList = dedup.DedupMessages(msgList)

	slices.SortFunc(msgList, func(a, b *msg.Message) int {
		return a.Date.Compare(b.Date)
	})

	return msgList, nil
}
