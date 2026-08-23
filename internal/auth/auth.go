package auth

import (
	"context"
	"fmt"
	"os"

	"github.com/awnumar/memguard"
	"github.com/go-faster/errors"
	"github.com/gotd/td/telegram"
	"github.com/gotd/td/telegram/auth"
	"github.com/gotd/td/telegram/auth/qrlogin"
	"github.com/gotd/td/telegram/auth/srpguard"
	"github.com/gotd/td/tg"
	"github.com/gotd/td/tgerr"
	"github.com/mdp/qrterminal/v3"
	"github.com/pietro-a/etgsearch/internal/etgerr"
)

type loginAuth struct {
	phone string
}

func (a *loginAuth) DoAuth(ctx context.Context, client *telegram.Client, dispatcher *tg.UpdateDispatcher) error {
	isAuthorized, err := IsAuthorized(ctx, client)
	if err != nil {
		return err
	}
	if isAuthorized {
		return nil
	}

	authenticator := NewAuthenticator(a.phone)
	flow := auth.NewFlow(
		authenticator,
		auth.SendCodeOptions{},
	)
	if err := client.Auth().IfNecessary(ctx, flow); err != nil {
		return err
	}

	return nil
}

type qrAuth struct{}

func (a *qrAuth) DoAuth(ctx context.Context, client *telegram.Client, dispatcher *tg.UpdateDispatcher) error {
	loggedIn := qrlogin.OnLoginToken(dispatcher)

	isAuthorized, err := IsAuthorized(ctx, client)
	if err != nil {
		return err
	}
	if isAuthorized {
		return nil
	}

	show := func(ctx context.Context, token qrlogin.Token) error {
		qrterminal.Generate(token.URL(), qrterminal.L, os.Stderr)
		return nil
	}

	if _, err := client.QR().Auth(ctx, loggedIn, show); err != nil {
		if !tgerr.Is(err, "SESSION_PASSWORD_NEEDED") {
			return err
		}

		for {
			fmt.Print("password: ")
			secret, err := readPassword()
			if err != nil {
				return err
			}

			buf := memguard.NewBufferFromBytes([]byte(secret))
			defer buf.Destroy()

			_, err = client.Auth().PasswordWith(
				ctx,
				srpguard.LockedBuffer(buf),
			)

			if err != nil {
				if errors.Is(err, auth.ErrPasswordInvalid) {
					fmt.Println("incorrect password, try again")
					continue
				}
				return err
			}

			return nil
		}
	}

	return nil
}

type apiAuth struct {
	session *AuthSession
}

func (a *apiAuth) DoAuth(ctx context.Context, client *telegram.Client, dispatcher *tg.UpdateDispatcher) error {
	loggedIn := qrlogin.OnLoginToken(dispatcher)

	isAuthorized, err := IsAuthorized(ctx, client)
	if err != nil {
		a.session.Fail(err)
		return err
	}
	if isAuthorized {
		a.session.Authorized()
		return nil
	}

	show := func(ctx context.Context, token qrlogin.Token) error {
		a.session.SetQR(token.URL())
		return nil
	}

	if _, err := client.QR().Auth(ctx, loggedIn, show); err != nil {
		if !tgerr.Is(err, "SESSION_PASSWORD_NEEDED") {
			a.session.Fail(err)
			return err
		}

		for {
			a.session.RequirePassword()
			req, err := a.session.WaitPassword(ctx)
			if err != nil {
				a.session.Fail(err)
				return err
			}

			buf := memguard.NewBufferFromBytes([]byte(req.password))
			_, err = client.Auth().PasswordWith(
				ctx,
				srpguard.LockedBuffer(buf),
			)
			buf.Destroy()

			if err == nil {
				req.result <- nil
				break
			}

			if errors.Is(err, auth.ErrPasswordInvalid) {
				a.session.IncorrectPassword()
				req.result <- etgerr.ErrAuthIncorrectPassword
				continue
			}

			req.result <- err
			a.session.Fail(err)
			return err
		}
	}

	a.session.Authorized()
	return nil
}

type Auth interface {
	DoAuth(context.Context, *telegram.Client, *tg.UpdateDispatcher) error
}

type AuthOptions struct {
	Phone   string
	Session *AuthSession
}

func NewAuth(t AuthType, opts *AuthOptions) Auth {
	switch t {
	case Login:
		return &loginAuth{
			phone: opts.Phone,
		}
	case QR:
		return new(qrAuth)
	case API:
		return &apiAuth{
			session: opts.Session,
		}
	}

	return nil
}

func IsAuthorized(ctx context.Context, client *telegram.Client) (bool, error) {
	status, err := client.Auth().Status(ctx)
	if err != nil {
		return false, err
	}
	return status.Authorized, nil
}
