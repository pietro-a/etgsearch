package search

import (
	"crypto/md5"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/gotd/td/tg"
	"github.com/pietro-a/etgsearch/internal/etgerr"
	"github.com/pietro-a/etgsearch/internal/msg"
	"github.com/pietro-a/etgsearch/internal/msg/search/cursor"
)

type SearchPage struct {
	Messages    []*msg.Message
	Channels    map[int64]*msg.Peer
	Users       map[int64]*msg.Peer
	SearchFlood *msg.SearchFloodInfo
	Cursor      *cursor.SearchCursor
}

func hashNormalizedText(s string) [16]byte {
	s = strings.TrimSpace(s)
	s = strings.Join(strings.Fields(s), " ")
	return md5.Sum([]byte(s))
}

func parseFwd(item *tg.Message) *msg.MessageRef {
	fwd, ok := item.GetFwdFrom()
	if !ok {
		return nil
	}

	rawFrom, ok := fwd.GetFromID()
	if !ok {
		return nil
	}

	var channelID int64
	switch from := rawFrom.(type) {
	case *tg.PeerChannel:
		channelID = from.GetChannelID()
	default:
		return nil
	}

	id, ok := fwd.GetChannelPost()
	if !ok {
		return nil
	}
	res := &msg.MessageRef{
		ID:        id,
		ChannelID: channelID,
	}

	return res
}

func parseAttrs(item *tg.Document, media *msg.Media) {
	for _, rawAttrs := range item.GetAttributes() {
		switch attrs := rawAttrs.(type) {
		case *tg.DocumentAttributeAudio:
			switch attrs.GetVoice() {
			case true:
				media.Type = msg.MediaVoice
			case false:
				media.Type = msg.MediaAudio
			}

			if duration, err := time.ParseDuration(fmt.Sprintf("%vs", attrs.GetDuration())); err == nil {
				media.Duration = &duration
			}
			if performer, ok := attrs.GetPerformer(); ok {
				media.Performer = &performer
			}
			if title, ok := attrs.GetTitle(); ok {
				media.Title = &title
			}
		case *tg.DocumentAttributeVideo:
			w := attrs.GetW()
			media.Width = &w
			h := attrs.GetH()
			media.Height = &h
			if duration, err := time.ParseDuration(fmt.Sprintf("%vs", attrs.GetDuration())); err == nil {
				media.Duration = &duration
			}
			if codec, ok := attrs.GetVideoCodec(); ok {
				media.VideoCodec = &codec
			}
		case *tg.DocumentAttributeFilename:
			if filename := attrs.GetFileName(); filename != "" {
				media.Filename = &filename
			}
		case *tg.DocumentAttributeImageSize:
			media.Type = msg.MediaImage
			w := attrs.GetW()
			media.Width = &w
			h := attrs.GetH()
			media.Height = &h
		}
	}
}

func parseMediaPhoto(item *tg.MessageMediaPhoto) *[]msg.Media {
	media := msg.ParsePhoto(item)
	if media == nil {
		return nil
	}
	res := []msg.Media{*media}

	return &res
}

func parseMediaDocument(item *tg.MessageMediaDocument) *[]msg.Media {
	rawDoc, ok := item.GetDocument()
	if !ok {
		return nil
	}
	res := make([]msg.Media, 1)

	switch {
	case item.GetVoice():
		res[0].Type = msg.MediaVoice
	case item.GetVideo():
		res[0].Type = msg.MediaVideo
	default:
		res[0].Type = msg.MediaDocument
	}

	switch doc := rawDoc.(type) {
	case *tg.Document:
		mimeType := doc.GetMimeType()
		res[0].MimeType = &mimeType
		size := doc.GetSize()
		res[0].Size = &size

		parseAttrs(doc, &res[0])

		res[0].Access.ID = doc.GetID()
		res[0].Access.AccessHash = doc.GetAccessHash()
		res[0].Access.FileReference = doc.GetFileReference()
		res[0].Access.DC = doc.GetDCID()
	default:
		return nil
	}

	return &res
}

func parseMedia(item *tg.Message) *[]msg.Media {
	rawMedia, ok := item.GetMedia()
	if !ok {
		return nil
	}

	var res *[]msg.Media
	switch media := rawMedia.(type) {
	case *tg.MessageMediaPhoto:
		res = parseMediaPhoto(media)
	case *tg.MessageMediaDocument:
		res = parseMediaDocument(media)
	default:
		return nil
	}

	return res
}

func parseMsg(item *tg.Message) *msg.Message {
	if item == nil {
		return nil
	}

	m := new(msg.Message)
	m.ID = item.GetID()
	m.Date = time.Unix(int64(item.GetDate()), 0).UTC()
	m.Message = item.GetMessage()
	m.TextHash = hashNormalizedText(m.Message)
	if views, ok := item.GetViews(); ok {
		m.Views = views
	}
	rawPeerID := item.GetPeerID()
	switch peerID := rawPeerID.(type) {
	case *tg.PeerChannel:
		m.ChannelID = peerID.GetChannelID()
	}

	if groupedID, ok := item.GetGroupedID(); ok {
		m.GroupedID = groupedID
	}

	m.ForwardedFrom = parseFwd(item)
	m.Media = parseMedia(item)

	return m
}

func parseSearchFlood(r *tg.MessagesMessagesSlice) *msg.SearchFloodInfo {
	if r == nil {
		return nil
	}

	fl := new(msg.SearchFloodInfo)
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

func parseChannel(item *tg.Channel) *msg.Peer {
	if item == nil {
		return nil
	}

	res := new(msg.Peer)
	title := item.GetTitle()
	res.Title = &title
	if userName, ok := item.GetUsername(); ok {
		res.Username = &userName
	}

	res.ID = item.GetID()
	if accessHash, ok := item.GetAccessHash(); ok {
		res.AccessHash = accessHash
	}

	photoRaw := item.GetPhoto()
	switch photo := photoRaw.(type) {
	case *tg.ChatPhoto:
		res.Photo = new(msg.ProfilePhoto)
		res.Photo.HasVideo = photo.GetHasVideo()
		if strippedThumb, ok := photo.GetStrippedThumb(); ok {
			res.Photo.StrippedThumb = strippedThumb
		}
		res.Photo.PhotoID = photo.GetPhotoID()
		res.Photo.DC = photo.GetDCID()
	}

	return res
}

func parseUser(item *tg.User) *msg.Peer {
	if item == nil {
		return nil
	}

	res := new(msg.Peer)
	res.Name = new(msg.Name)
	if firstName, ok := item.GetFirstName(); ok {
		res.Name.FirstName = firstName
	}
	if lastName, ok := item.GetLastName(); ok {
		res.Name.LastName = lastName
	}
	if username, ok := item.GetUsername(); ok {
		res.Username = &username
	}

	res.ID = item.GetID()
	if accessHash, ok := item.GetAccessHash(); ok {
		res.AccessHash = accessHash
	}

	if photoRaw, ok := item.GetPhoto(); ok {
		switch photo := photoRaw.(type) {
		case *tg.UserProfilePhoto:
			res.Photo = new(msg.ProfilePhoto)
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

func NewSearchPage(raw tg.MessagesMessagesClass, logger *slog.Logger) (*SearchPage, error) {
	page := new(SearchPage)

	var (
		ml    []tg.MessageClass
		cl    []tg.ChatClass
		ul    []tg.UserClass
		slice *tg.MessagesMessagesSlice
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
		slice = r

		page.SearchFlood = parseSearchFlood(r)
	default:
		err := etgerr.ErrUnexpectedMsgListType
		logger.Warn("unexpected MessagesMessagesClass", "type", fmt.Sprintf("%T", r))
		return nil, err
	}

	channels := make(cursor.ChannelsMap, len(cl))
	page.Channels = make(map[int64]*msg.Peer)
	for _, c := range cl {
		switch cp := c.(type) {
		case *tg.Channel:
			id := cp.GetID()
			page.Channels[id] = parseChannel(cp)
			channels[id] = cp
		default:
			continue
		}
	}
	page.Users = make(map[int64]*msg.Peer)
	for _, u := range ul {
		switch up := u.(type) {
		case *tg.User:
			page.Users[up.GetID()] = parseUser(up)
		default:
			continue
		}
	}

	if slice != nil && len(ml) > 0 {
		cur, err := cursor.NewSearchCursor(slice, channels, logger)
		if err != nil {
			return nil, err
		}
		page.Cursor = cur
	}

	page.Messages = make([]*msg.Message, 0, len(ml))
	for _, m := range ml {
		switch mp := m.(type) {
		case *tg.Message:
			rawPeerID := mp.GetPeerID()
			switch peerID := rawPeerID.(type) {
			case *tg.PeerChannel:
				channelID := peerID.GetChannelID()
				if _, ok := page.Channels[channelID]; ok {
					page.Messages = append(page.Messages, parseMsg(mp))
				}
			default:
				continue
			}
		default:
			continue
		}
	}

	return page, nil
}
