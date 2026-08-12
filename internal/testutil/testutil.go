package testutil

import (
	"io"
	"log/slog"

	"github.com/gotd/td/tg"
)

func TestLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

func TestMessage(id int, date int, channelID int64, text string) *tg.Message {
	return &tg.Message{
		ID:   id,
		Date: date,
		PeerID: &tg.PeerChannel{
			ChannelID: channelID,
		},
		Message: text,
	}
}

func TestEmptyMessage(id int) *tg.MessageEmpty {
	return &tg.MessageEmpty{
		ID: id,
	}
}

func TestChannel(id int64, accessHash int64, username, title string) *tg.Channel {
	channel := &tg.Channel{
		ID:         id,
		AccessHash: accessHash,
		Username:   username,
		Title:      title,
	}
	channel.SetFlags()

	return channel
}

func TestMessagesSlice(nextRate int, channel *tg.Channel, messages ...tg.MessageClass) *tg.MessagesMessagesSlice {
	return &tg.MessagesMessagesSlice{
		Messages: messages,
		Chats: []tg.ChatClass{
			channel,
		},
		NextRate: nextRate,
	}
}

func TestMessages(channel *tg.Channel, messages ...tg.MessageClass) *tg.MessagesMessages {
	return &tg.MessagesMessages{
		Messages: messages,
		Chats: []tg.ChatClass{
			channel,
		},
	}
}
