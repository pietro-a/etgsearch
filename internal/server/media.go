package server

import (
	"net/http"

	"github.com/labstack/echo/v5"
	"github.com/pietro-a/etgsearch/internal/api"
	"github.com/pietro-a/etgsearch/internal/etgerr"
)

func (srv Server) GetMedia(ctx *echo.Context, id api.MediaId) error {
	item := srv.mediaCache.Cache.Get(id)
	if item == nil {
		return echo.NewHTTPError(http.StatusNotFound, etgerr.ErrMediaNotFound.Error())
	}

	res := item.Value()
	return ctx.JSON(http.StatusOK, res)
}
