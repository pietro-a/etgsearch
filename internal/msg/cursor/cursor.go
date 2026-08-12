package cursor

import (
	"fmt"
	"log/slog"

	"github.com/gotd/td/tg"
	"github.com/pietro-a/etgsearch/internal/etgerr"
)

type Cursor struct {
	OffsetRate int
	OffsetPeer tg.InputPeerClass
	OffsetId   int
}

func NewCursor(r *tg.MessagesMessagesSlice, logger *slog.Logger) (*Cursor, error) {
	if len(r.Messages) == 0 {
		return nil, nil
	}

	cur := new(Cursor)
	cur.OffsetRate = r.NextRate

	channels := make(map[int64]*tg.Channel, len(r.Chats))

	for _, chat := range r.Chats {
		if ch, ok := chat.(*tg.Channel); ok {
			channels[ch.ID] = ch
		}
	}

	var peer *tg.PeerChannel
	var ok bool

	switch last := r.Messages[len(r.Messages)-1].(type) {
	case *tg.Message:
		cur.OffsetId = last.ID
		peer, ok = last.PeerID.(*tg.PeerChannel)
		if !ok {
			logger.Warn("unexpected PeerClass", "type", fmt.Sprintf("%T", peer))
			return nil, etgerr.ErrUnexpectedPeerType
		}
	case *tg.MessageEmpty:
		cur.OffsetId = last.ID
		peer, ok = last.PeerID.(*tg.PeerChannel)
		if !ok {
			logger.Warn("unexpected PeerClass", "type", fmt.Sprintf("%T", peer))
			return nil, etgerr.ErrUnexpectedPeerType
		}
	case *tg.MessageService:
		cur.OffsetId = last.ID
		peer, ok = last.PeerID.(*tg.PeerChannel)
		if !ok {
			logger.Warn("unexpected PeerClass", "type", fmt.Sprintf("%T", peer))
			return nil, etgerr.ErrUnexpectedPeerType
		}
	default:
		logger.Warn("unexpected MessageClass", "type", fmt.Sprintf("%T", last))
		return nil, etgerr.ErrUnexpectedMessageType
	}

	ch, ok := channels[peer.GetChannelID()]
	if !ok {
		return nil, etgerr.ErrPeerNotFound
	}
	accessHash, ok := ch.GetAccessHash()
	if !ok {
		return nil, etgerr.ErrNoAccessHash
	}

	cur.OffsetPeer = &tg.InputPeerChannel{
		ChannelID:  ch.GetID(),
		AccessHash: accessHash,
	}

	return cur, nil
}
