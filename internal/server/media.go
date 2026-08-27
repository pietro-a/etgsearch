package server

import (
	"net/http"

	"github.com/go-faster/errors"
	"github.com/labstack/echo/v5"
	"github.com/pietro-a/etgsearch/internal/api"
	"github.com/pietro-a/etgsearch/pkg/etgerr"
	"github.com/pietro-a/etgsearch/pkg/telegram/media"
)

func (srv *Server) GetMedia(ctx *echo.Context, id api.MediaId) error {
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

	m, ok := srv.dataCache.GetMedia(id)
	if !ok {
		return echo.NewHTTPError(http.StatusNotFound, etgerr.ErrMediaNotFound.Error())
	}

	res, err := media.DownloadMedia(m, sessionID.String(), ctx.Logger())
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}

	return ctx.Blob(http.StatusOK, res.MimeType, res.Data)
}

func (srv *Server) GetProfilePhoto(ctx *echo.Context, id api.MediaId) error {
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

	p, ok := srv.dataCache.GetPeer(id)
	if !ok {
		return echo.NewHTTPError(http.StatusNotFound, etgerr.ErrPeerNotFound.Error())
	}

	res, err := media.DownloadProfilePhoto(p, sessionID.String(), ctx.Logger())
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}

	return ctx.Blob(http.StatusOK, res.MimeType, res.Data)
}
