package msg

import (
	"fmt"
	"log/slog"
	"time"

	"github.com/gotd/td/tg"
	"github.com/pietro-a/etgsearch/internal/etgerr"
	"github.com/pietro-a/etgsearch/internal/msg/cursor"
)

type Page struct {
	Messages    []*Message
	Channels    map[int64]*Peer
	Users       map[int64]*Peer
	SearchFlood *SearchFloodInfo
	Cursor      *cursor.Cursor
}

func parseMsg(item *tg.Message) *Message {
	if item == nil {
		return nil
	}

	m := new(Message)
	m.ID = item.GetID()
	m.Date = time.Unix(int64(item.GetDate()), 0).UTC()
	m.Message = item.GetMessage()
	rawPeerID := item.GetPeerID()
	switch peerID := rawPeerID.(type) {
	case *tg.PeerChannel:
		m.ChannelID = peerID.GetChannelID()
	}

	if fwd, ok := item.GetFwdFrom(); ok {
		var channelID int64
		if rawFrom, ok := fwd.GetFromID(); ok {
			switch from := rawFrom.(type) {
			case *tg.PeerChannel:
				channelID = from.GetChannelID()
			}
		}
		if id, ok := fwd.GetChannelPost(); ok {
			m.ForwardedFrom = &MessageRef{
				ID:        id,
				ChannelID: channelID,
			}
		}
	}

	return m
}

func parseSearchFlood(r *tg.MessagesMessagesSlice) *SearchFloodInfo {
	if r == nil {
		return nil
	}

	fl := new(SearchFloodInfo)
	if sf, ok := r.GetSearchFlood(); ok {
		fl.QueryIsFree = sf.GetQueryIsFree()
		fl.TotalDaily = sf.GetTotalDaily()
		fl.Remains = sf.GetRemains()
		fl.StarsAmount = sf.GetStarsAmount()

		if waitTill, ok := r.SearchFlood.GetWaitTill(); ok {
			t := time.Unix(int64(waitTill), 0).UTC()
			fl.WaitTill = &t
		}
	}

	return fl
}

func parseChannel(item *tg.Channel) *Peer {
	if item == nil {
		return nil
	}

	res := new(Peer)
	title := item.GetTitle()
	res.Title = &title
	if userName, ok := item.GetUsername(); ok {
		res.Username = userName
	}

	photoRaw := item.GetPhoto()
	switch photo := photoRaw.(type) {
	case *tg.ChatPhoto:
		res.Photo.HasVideo = photo.GetHasVideo()
		if strippedThumb, ok := photo.GetStrippedThumb(); ok {
			res.Photo.StrippedThumb = strippedThumb
		}
		res.Photo.PhotoID = photo.GetPhotoID()
		res.Photo.DC = photo.GetDCID()
	}

	return res
}

func parseUser(item *tg.User) *Peer {
	if item == nil {
		return nil
	}

	res := new(Peer)
	res.Name = new(Name)
	if firstName, ok := item.GetFirstName(); ok {
		res.Name.FirstName = firstName
	}
	if lastName, ok := item.GetLastName(); ok {
		res.Name.LastName = lastName
	}
	if username, ok := item.GetUsername(); ok {
		res.Username = username
	}

	if photoRaw, ok := item.GetPhoto(); ok {
		switch photo := photoRaw.(type) {
		case *tg.UserProfilePhoto:
			res.Photo.HasVideo = photo.GetHasVideo()
			if strippedThumb, ok := photo.GetStrippedThumb(); ok {
				res.Photo.StrippedThumb = strippedThumb
			}
			res.Photo.PhotoID = photo.GetPhotoID()
			res.Photo.DC = photo.GetDCID()
		}
	}

	return res
}

func NewPage(raw tg.MessagesMessagesClass, logger *slog.Logger) (*Page, error) {
	page := new(Page)

	var (
		ml []tg.MessageClass
		cl []tg.ChatClass
		ul []tg.UserClass
	)

	switch r := raw.(type) {
	case *tg.MessagesMessages:
		ml = r.Messages
		cl = r.Chats
		ul = r.Users
	case *tg.MessagesMessagesSlice:
		ml = r.Messages
		cl = r.Chats
		ul = r.Users
		if len(ml) > 0 {
			cur, err := cursor.NewCursor(r, logger)
			if err != nil {
				return nil, err
			}
			page.Cursor = cur
		}
		page.SearchFlood = parseSearchFlood(r)
	default:
		err := etgerr.ErrUnexpectedMsgListType
		logger.Warn("unexpected MessagesMessagesClass", "type", fmt.Sprintf("%T", r))
		return nil, err
	}

	// b, _ := json.Marshal(ml)
	// fmt.Fprintln(os.Stderr, string(b))
	page.Messages = make([]*Message, 0, len(ml))
	for _, m := range ml {
		switch mp := m.(type) {
		case *tg.Message:
			page.Messages = append(page.Messages, parseMsg(mp))
		default:
			continue
		}
	}
	page.Channels = make(map[int64]*Peer)
	for _, c := range cl {
		switch cp := c.(type) {
		case *tg.Channel:
			page.Channels[cp.GetID()] = parseChannel(cp)
		default:
			continue
		}
	}
	page.Users = make(map[int64]*Peer)
	for _, u := range ul {
		switch up := u.(type) {
		case *tg.User:
			page.Users[up.GetID()] = parseUser(up)
		default:
			continue
		}
	}

	return page, nil
}
