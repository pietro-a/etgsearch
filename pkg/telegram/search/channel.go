package search

import (
	"context"

	"github.com/gotd/td/tg"
	"github.com/gotd/td/tgerr"
	"github.com/pietro-a/etgsearch/internal/msg"
	"github.com/pietro-a/etgsearch/pkg/etgerr"
)

func parseMessages(rawMsgList []tg.MessageClass, groupedID int64) *[]msg.Media {
	imagesList := make([]msg.Media, 0, 10)

	for _, rawMsg := range rawMsgList {
		switch m := rawMsg.(type) {
		case *tg.Message:
			if mgi, ok := m.GetGroupedID(); !ok || mgi != groupedID {
				continue
			}

			var image *msg.Media
			rawMedia, ok := m.GetMedia()
			if !ok {
				continue
			}
			switch media := rawMedia.(type) {
			case *tg.MessageMediaPhoto:
				if image = msg.ParsePhoto(media); image == nil {
					continue
				}
			default:
				continue
			}

			imagesList = append(imagesList, *image)
		}
	}

	if len(imagesList) == 0 {
		return nil
	}

	return &imagesList
}

func getPhotos(ctx context.Context, api telegramSearchAPI, messageID int, groupedID, channelID, accessHash int64) (*[]msg.Media, error) {
	reqChannel := new(tg.ChannelsGetMessagesRequest)
	reqChannel.Channel = &tg.InputChannel{
		ChannelID:  channelID,
		AccessHash: accessHash,
	}
	startID := max(messageID-10, 1)
	endID := messageID + 10
	for id := startID; id <= endID; id++ {
		reqChannel.ID = append(reqChannel.ID, &tg.InputMessageID{ID: id})
	}

	var imagesList *[]msg.Media
	for {
		res, err := api.ChannelsGetMessages(ctx, reqChannel)
		if flood, err := tgerr.FloodWait(ctx, err); err != nil {
			if flood {
				continue
			}
			return nil, err
		}
		switch r := res.(type) {
		case *tg.MessagesChannelMessages:
			imagesList = parseMessages(r.Messages, groupedID)
		default:
			return nil, etgerr.ErrUnsupportedChannelType
		}

		break
	}

	return imagesList, nil
}
