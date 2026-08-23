package telegram

import (
	"context"
	"fmt"
	"log/slog"
	"path/filepath"

	"github.com/gotd/log/logslog"
	"github.com/gotd/td/session"
	"github.com/gotd/td/telegram"
	"github.com/gotd/td/tg"
	"github.com/pietro-a/etgsearch/internal/auth"
	"github.com/pietro-a/etgsearch/pkg/config"
	"github.com/pietro-a/etgsearch/pkg/etgerr"
	tgconfig "github.com/pietro-a/etgsearch/pkg/telegram/config"
)

const (
	DefaultSessionName = "session"
)

type Telegram struct {
	ctx        context.Context
	authType   auth.AuthType
	dispatcher tg.UpdateDispatcher
	client     *telegram.Client
}

func New(sessionName string, ctx context.Context, logger *slog.Logger) *Telegram {
	cfg := config.GetConfig()

	c := new(Telegram)

	c.ctx = ctx
	c.authType = cfg.Telegram.AuthType
	c.dispatcher = tg.NewUpdateDispatcher()

	opts := telegram.Options{
		Logger:        logslog.New(logger),
		UpdateHandler: c.dispatcher,
	}

	if sessionPath, err := tgconfig.SessionPath(); err == nil {
		if sessionName == "" {
			sessionName = DefaultSessionName
		}

		opts.SessionStorage = &session.FileStorage{
			Path: filepath.Join(sessionPath, fmt.Sprintf("%s.json", sessionName)),
		}
	}

	c.client = telegram.NewClient(cfg.Telegram.AppID, cfg.Telegram.AppHash, opts)

	return c
}

func (c *Telegram) Auth(opts *auth.AuthOptions) error {
	return c.client.Run(c.ctx, func(ctx context.Context) error {
		if err := auth.NewAuth(c.authType, opts).DoAuth(ctx, c.client, &c.dispatcher); err != nil {
			return err
		}

		return nil
	})
}

func (c *Telegram) RunWithAuth(opts *auth.AuthOptions, f func(ctx context.Context) error) error {
	return c.client.Run(c.ctx, func(ctx context.Context) error {
		if err := auth.NewAuth(c.authType, opts).DoAuth(ctx, c.client, &c.dispatcher); err != nil {
			return err
		}

		if err := f(c.ctx); err != nil {
			return err
		}

		return nil
	})
}

func (c *Telegram) Run(f func(ctx context.Context) error) error {
	return c.client.Run(c.ctx, func(ctx context.Context) error {
		isAuthorized, err := auth.IsAuthorized(ctx, c.client)
		if err != nil {
			return err
		}
		if !isAuthorized {
			return etgerr.ErrNotAuthorized
		}

		if err := f(c.ctx); err != nil {
			return err
		}

		return nil
	})
}

func (c *Telegram) TelegramAPI() *tg.Client {
	return c.client.API()
}
