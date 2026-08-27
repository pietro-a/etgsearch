package server

import (
	"math"
	"net/http"
	"time"

	"github.com/go-faster/errors"
	"github.com/labstack/echo/v5"
	"github.com/pietro-a/etgsearch/internal/api"
	"github.com/pietro-a/etgsearch/internal/msg"
	"github.com/pietro-a/etgsearch/pkg/etgerr"
	"github.com/pietro-a/etgsearch/pkg/telegram/search"
	"github.com/pietro-a/etgsearch/pkg/telegram/search/sort"
)

func int32Ptr(v *int) *int32 {
	if v == nil {
		return nil
	}
	x := int32(*v)
	return &x
}

func searchDataFromParams(params api.SearchParams) (*search.SearchData, error) {
	blacklist := params.Blacklist
	if blacklist == nil {
		blacklist = new([]string)
	}

	mediaFilterReq := params.Media
	if mediaFilterReq == nil {
		mediaFilterReq = new([]api.MediaType)
	}
	mediaFilter := make([]msg.MediaType, 0, len(*mediaFilterReq))
	for _, m := range *mediaFilterReq {
		mf, err := msg.NewMediaType(string(m))
		if err != nil {
			return nil, err
		}
		mediaFilter = append(mediaFilter, mf)
	}

	var mediaFilterInc bool
	mediaFilterIncReq := params.MediaMode
	if mediaFilterIncReq != nil {
		switch *mediaFilterIncReq {
		case api.Include:
			mediaFilterInc = true
		case api.Exclude:
			mediaFilterInc = false
		default:
			mediaFilterInc = false
		}
	}

	var fromDate, toDate *time.Time
	if params.From != nil {
		t := params.From.Time
		fromDate = &t
	}
	if params.To != nil {
		t := params.To.Time
		toDate = &t
	}

	searchData := &search.SearchData{
		Hashtag:        params.Hashtag,
		Blacklist:      *blacklist,
		MediaFilter:    mediaFilter,
		MediaFilterInc: mediaFilterInc,
		FromDate:       fromDate,
		ToDate:         toDate,
	}

	return searchData, nil
}

func sortFromParams(params api.SearchParams) (sort.SortingType, sort.SortingOrderType, error) {
	var sortingReqStr, orderReqStr string

	sortingReq := params.Sort
	if sortingReq != nil {
		sortingReqStr = string(*sortingReq)
	}
	sorting, err := sort.NewSortingType(sortingReqStr)
	if err != nil {
		return sort.UnknownSorting, sort.UnknownSortingOrder, err
	}

	orderReq := params.Order
	if orderReq != nil {
		orderReqStr = string(*orderReq)
	}
	order, err := sort.NewSortingOrderType(orderReqStr)
	if err != nil {
		return sort.UnknownSorting, sort.UnknownSortingOrder, err
	}

	return sorting, order, nil
}

func parsePeer(item *msg.Peer) *api.Peer {
	if item == nil {
		return nil
	}

	var name *api.Name
	if item.Name != nil {
		name = &api.Name{
			FirstName: item.Name.FirstName,
			LastName:  item.Name.LastName,
		}
	}

	return &api.Peer{
		Name:           name,
		ProfilePhotoId: &item.ProfilePhotoID,
		Title:          item.Title,
		Username:       item.Username,
	}
}

func parseMessageRef(item *msg.MessageRef) *api.MessageRef {
	if item == nil {
		return nil
	}

	return &api.MessageRef{
		ChannelId: item.ChannelID,
		Id:        int32(item.ID),
	}
}

func parseForwarders(item *[]msg.MessageRef) *[]api.MessageRef {
	if item == nil {
		return nil
	}

	res := make([]api.MessageRef, 0, len(*item))
	for _, v := range *item {
		ref := parseMessageRef(&v)
		res = append(res, *ref)
	}

	return &res
}

func parseMedia(item *[]msg.Media) (*[]api.Media, error) {
	if item == nil {
		return nil, nil
	}

	res := make([]api.Media, 0, len(*item))
	for _, v := range *item {
		var duration *float64
		if v.Duration != nil {
			d := math.Round(float64((*v.Duration).Milliseconds())/10) / 100
			duration = &d
		}
		width := int32Ptr(v.Width)
		height := int32Ptr(v.Height)
		mediaType := api.MediaType(v.Type)
		if !mediaType.Valid() {
			return nil, etgerr.ErrUnsupportedMediaType
		}

		m := api.Media{
			Duration:   duration,
			Filename:   v.Filename,
			Height:     height,
			MediaId:    &v.MediaID,
			MimeType:   v.MimeType,
			Performer:  v.Performer,
			Size:       v.Size,
			Title:      v.Title,
			Type:       mediaType,
			VideoCodec: v.VideoCodec,
			Width:      width,
		}
		res = append(res, m)
	}

	return &res, nil
}

func parseMsgList(msgList []*msg.Message) ([]api.Message, error) {
	resp := make([]api.Message, 0, len(msgList))

	for _, m := range msgList {
		peer := parsePeer(m.Channel)
		fwdFrom := parseMessageRef(m.ForwardedFrom)
		fwd := parseForwarders(m.Forwarders)
		media, err := parseMedia(m.Media)
		if err != nil {
			return nil, err
		}

		r := api.Message{
			Channel:       peer,
			ChannelId:     m.ChannelID,
			Date:          m.Date,
			ForwardedFrom: fwdFrom,
			Forwarders:    fwd,
			Id:            int32(m.ID),
			Media:         media,
			Message:       m.Message,
			Views:         int32(m.Views),
		}

		resp = append(resp, r)
	}

	return resp, nil
}

func (srv *Server) Search(ctx *echo.Context, params api.SearchParams) error {
	sessionCookie, err := ctx.Cookie(sessCookieName)
	if err != nil {
		switch {
		case errors.Is(err, http.ErrNoCookie):
			return echo.NewHTTPError(http.StatusUnauthorized, etgerr.ErrAuthSessionNotFound.Error())
		default:
			return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
		}
	}
	sessionHash := sessionCookie.Value
	sessionID, ok := srv.sessionDB.GetSession(sessionHash)
	if !ok {
		if _, ok := srv.dataCache.GetSession(sessionHash); !ok {
			deleteAuthCookie(ctx)
		}
		return echo.NewHTTPError(http.StatusUnauthorized, etgerr.ErrAuthSessionNotFound.Error())
	}

	searchData, err := searchDataFromParams(params)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}

	sorting, order, err := sortFromParams(params)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}

	msgList, err := search.Search(searchData, sessionID.String(), false, ctx.Logger())
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}

	for _, message := range msgList {
		if message.Channel != nil {
			message.Channel.ProfilePhotoID = srv.dataCache.AddPeer(*message.Channel)
		}
		if message.Media != nil {
			for i := range *message.Media {
				(*message.Media)[i].MediaID = srv.dataCache.AddMedia((*message.Media)[i])
			}
		}
	}

	sort.SortMessages(msgList, sorting, order)

	res, err := parseMsgList(msgList)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}

	return ctx.JSON(http.StatusOK, res)
}
