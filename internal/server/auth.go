package server

import (
	"context"
	"net/http"
	"time"

	"github.com/go-faster/errors"
	"github.com/labstack/echo/v5"
	"github.com/pietro-a/etgsearch/internal/api"
	"github.com/pietro-a/etgsearch/internal/auth"
	"github.com/pietro-a/etgsearch/internal/config"
	"github.com/pietro-a/etgsearch/pkg/etgerr"
	"github.com/pietro-a/etgsearch/pkg/telegram"
)

const authCookiePath = "/api"

func getAuthCookie() *http.Cookie {
	cfg := config.GetConfig()
	return &http.Cookie{
		Name:     sessCookieName,
		Value:    "",
		Path:     authCookiePath,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   cfg.Server.Secure,
	}
}

func deleteAuthCookie(ctx *echo.Context) {
	cookie := getAuthCookie()
	cookie.Value = ""
	cookie.MaxAge = -1
	ctx.SetCookie(cookie)
}

func (srv *Server) GetAuthQR(ctx *echo.Context) error {
	tgCtx, cancel := context.WithCancel(context.Background())
	session := auth.NewAuthSession(cancel)
	sessionID := session.GetID()
	sessionHash := srv.dataCache.AddSession(session)

	cfg := config.GetConfig()
	cfg.Telegram.AuthType = auth.API
	opts := &auth.AuthOptions{
		Session: session,
	}

	telegram := telegram.New(sessionID.String(), tgCtx, ctx.Logger())

	go func() {
		defer cancel()

		if err := telegram.Auth(opts); err != nil {
			session.Fail(err)
			srv.sessionStore.Delete(session.GetID())
			srv.dataCache.DeleteSession(sessionHash)
			return
		}

		if session.GetState() == auth.AuthAuthorized {
			srv.sessionDB.StoreSession(sessionHash, session.GetID())
			srv.dataCache.DeleteSession(sessionHash)
		}
	}()

	<-session.Ready()
	switch session.GetState() {
	case auth.AuthQR:
		res := &api.AuthUrl{
			Url: session.GetQR(),
		}
		cookie := getAuthCookie()
		cookie.Value = sessionHash
		cookie.Expires = time.Now().AddDate(100, 0, 0)
		ctx.SetCookie(cookie)
		return ctx.JSON(http.StatusAccepted, res)
	case auth.AuthPassword:
		// It shouldn't happen
		return echo.NewHTTPError(http.StatusInternalServerError, etgerr.ErrAuthSessionFailed.Error())
	case auth.AuthAuthorized:
		res := &api.AuthState{
			State: session.GetState().String(),
		}
		return ctx.JSON(http.StatusOK, res)
	case auth.AuthFailed:
		return echo.NewHTTPError(http.StatusInternalServerError, session.GetError().Error())
	}

	// It shouldn't happen
	return echo.NewHTTPError(http.StatusInternalServerError, etgerr.ErrAuthSessionFailed.Error())
}

func (srv *Server) SubmitAuthPassword(ctx *echo.Context, params api.SubmitAuthPasswordParams) error {
	sessionCookie, err := ctx.Cookie(sessCookieName)
	if err != nil {
		switch {
		case errors.Is(err, http.ErrNoCookie):
			return echo.NewHTTPError(http.StatusNotFound, etgerr.ErrAuthSessionNotFound.Error())
		default:
			return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
		}
	}
	sessionHash := sessionCookie.Value

	session, ok := srv.dataCache.GetSession(sessionHash)
	if !ok {
		if _, ok := srv.sessionDB.GetSession(sessionHash); !ok {
			deleteAuthCookie(ctx)
		}
		return echo.NewHTTPError(http.StatusNotFound, etgerr.ErrAuthSessionNotFound.Error())
	}

	if session.GetState() != auth.AuthPassword {
		deleteAuthCookie(ctx)
		return echo.NewHTTPError(http.StatusInternalServerError, etgerr.ErrAuthIncorrectState.Error())
	}

	if err := session.SubmitPassword(
		ctx.Request().Context(),
		params.Password,
	); err != nil {
		switch {
		case errors.Is(err, etgerr.ErrAuthIncorrectPassword):
			return echo.NewHTTPError(http.StatusBadRequest, err.Error())
		case errors.Is(err, etgerr.ErrAuthSessionFinished):
			return echo.NewHTTPError(http.StatusConflict, err.Error())
		default:
			return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
		}
	}

	res := &api.AuthState{
		State: session.GetState().String(),
	}

	return ctx.JSON(http.StatusOK, res)
}

func (srv *Server) DeleteAuth(ctx *echo.Context) error {
	sessionCookie, err := ctx.Cookie(sessCookieName)
	if err != nil {
		switch {
		case errors.Is(err, http.ErrNoCookie):
			return echo.NewHTTPError(http.StatusNotFound, etgerr.ErrAuthSessionNotFound.Error())
		default:
			return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
		}
	}
	sessionHash := sessionCookie.Value

	if sessionID, ok := srv.sessionDB.GetSession(sessionHash); ok {
		srv.sessionDB.DeleteSession(sessionHash)
		srv.sessionStore.Delete(sessionID)
	}

	deleteAuthCookie(ctx)
	return ctx.NoContent(http.StatusNoContent)
}

func (srv *Server) GetAuthState(ctx *echo.Context) error {
	sessionCookie, err := ctx.Cookie(sessCookieName)
	if err != nil {
		switch {
		case errors.Is(err, http.ErrNoCookie):
			return echo.NewHTTPError(http.StatusNotFound, etgerr.ErrAuthSessionNotFound.Error())
		default:
			return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
		}
	}
	sessionHash := sessionCookie.Value

	session, ok := srv.dataCache.GetSession(sessionHash)
	if !ok {
		if _, ok := srv.sessionDB.GetSession(sessionHash); !ok {
			deleteAuthCookie(ctx)
		}
		return echo.NewHTTPError(http.StatusNotFound, etgerr.ErrAuthSessionNotFound.Error())
	}

	res := &api.AuthState{
		State: session.GetState().String(),
	}

	return ctx.JSON(http.StatusOK, res)
}
