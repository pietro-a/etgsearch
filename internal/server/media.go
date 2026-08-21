package server

import (
	"net/http"

	"github.com/labstack/echo/v5"
	"github.com/pietro-a/etgsearch/internal/api"
	"github.com/pietro-a/etgsearch/internal/etgerr"
	"github.com/pietro-a/etgsearch/pkg/telegram/media"
)

func (srv Server) GetMedia(ctx *echo.Context, id api.MediaId) error {
	item := srv.dataCache.MediaCache.Get(id)
	if item == nil {
		return echo.NewHTTPError(http.StatusNotFound, etgerr.ErrMediaNotFound.Error())
	}

	m := item.Value()
	res, err := media.DownloadMedia(m, "session", ctx.Logger())
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}

	return ctx.Blob(http.StatusOK, res.MimeType, res.Data)
}

func (srv Server) GetProfilePhoto(ctx *echo.Context, id api.MediaId) error {
	item := srv.dataCache.PeerCache.Get(id)
	if item == nil {
		return echo.NewHTTPError(http.StatusNotFound, etgerr.ErrPeerNotFound.Error())
	}

	p := item.Value()
	res, err := media.DownloadProfilePhoto(p, "session", ctx.Logger())
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}

	return ctx.Blob(http.StatusOK, res.MimeType, res.Data)
}
