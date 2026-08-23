package server

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/go-faster/errors"
	"github.com/google/uuid"
	"github.com/labstack/echo/v5"
	"github.com/pietro-a/etgsearch/internal/api"
	"github.com/pietro-a/etgsearch/internal/auth"
	"github.com/pietro-a/etgsearch/internal/etgerr"
	"github.com/pietro-a/etgsearch/pkg/config"
	"github.com/pietro-a/etgsearch/pkg/telegram"
)

func (srv *Server) GetAuthQR(ctx *echo.Context) error {
	sessionID := uuid.New()

	session := auth.NewAuthSession()

	srv.authMu.Lock()
	srv.sessions[sessionID] = session
	srv.authMu.Unlock()

	cfg := config.GetConfig()
	cfg.Telegram.AuthType = auth.API
	opts := &auth.AuthOptions{
		Session: session,
	}

	d, err := time.ParseDuration(fmt.Sprintf("%vs", cfg.Server.AuthTimeout))
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, errors.Wrap(err, etgerr.ErrInvalidAuthTimeout.Error()).Error())
	}
	tgCtx, cancel := context.WithTimeout(
		context.Background(),
		time.Duration(d),
	)
	telegram := telegram.New(sessionID.String(), tgCtx, ctx.Logger())

	go func() {
		defer cancel()

		if err := telegram.Auth(opts); err != nil {
			session.Fail(err)
		}
	}()

	<-session.Ready()
	switch session.GetState() {
	case auth.AuthQR:
		res := &api.AuthUrl{
			Url: session.GetQR(),
		}
		ctx.SetCookie(&http.Cookie{
			Name:     sessCookieName,
			Value:    sessionID.String(),
			HttpOnly: true,
			SameSite: http.SameSiteLaxMode,
			Secure:   cfg.Server.Secure,
		})
		return ctx.JSON(http.StatusAccepted, res)
	case auth.AuthPassword:
		// It shouldn't happen
		return echo.NewHTTPError(http.StatusInternalServerError, errors.Wrap(err, etgerr.ErrAuthSessionFailed.Error()).Error())
	case auth.AuthAuthorized:
		res := &api.AuthState{
			State: session.GetState().String(),
		}
		return ctx.JSON(http.StatusOK, res)
	case auth.AuthFailed:
		return echo.NewHTTPError(http.StatusInternalServerError, session.GetError().Error())
	}

	// It shouldn't happen
	return echo.NewHTTPError(http.StatusInternalServerError, errors.Wrap(err, etgerr.ErrAuthSessionFailed.Error()).Error())
}

func (srv *Server) SubmitAuthPassword(ctx *echo.Context, params api.SubmitAuthPasswordParams) error {
	sessionCookie, err := ctx.Cookie(sessCookieName)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}
	sessionID, err := uuid.Parse(sessionCookie.Value)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}

	srv.authMu.Lock()
	session, ok := srv.sessions[sessionID]
	srv.authMu.Unlock()
	if !ok {
		return echo.NewHTTPError(http.StatusNotFound, etgerr.ErrAuthSessionNotFound.Error())
	}

	if session.GetState() != auth.AuthPassword {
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

	srv.authMu.Lock()
	delete(srv.sessions, sessionID)
	srv.authMu.Unlock()

	return ctx.JSON(http.StatusOK, res)
}

func (srv *Server) DeleteAuth(ctx *echo.Context) error {
	ctx.SetCookie(&http.Cookie{
		Name:    sessCookieName,
		Value:   "",
		Expires: time.Unix(0, 0),
		MaxAge:  -1,
	})

	return ctx.NoContent(http.StatusNoContent)
}

func (srv *Server) GetAuthState(ctx *echo.Context) error {
	sessionCookie, err := ctx.Cookie(sessCookieName)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}
	sessionID, err := uuid.Parse(sessionCookie.Value)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}

	srv.authMu.Lock()
	session, ok := srv.sessions[sessionID]
	srv.authMu.Unlock()
	if !ok {
		return echo.NewHTTPError(http.StatusNotFound, etgerr.ErrAuthSessionNotFound.Error())
	}

	res := &api.AuthState{
		State: session.GetState().String(),
	}

	return ctx.JSON(http.StatusOK, res)
}
