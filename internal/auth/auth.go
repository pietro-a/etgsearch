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
)

type loginAuth struct{}

func (a *loginAuth) DoAuth(ctx context.Context, client *telegram.Client, dispatcher *tg.UpdateDispatcher) error {
	status, err := client.Auth().Status(ctx)
	if err != nil {
		return err
	}
	if status.Authorized {
		return nil
	}

	authenticator := NewAuthenticator("")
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

	status, err := client.Auth().Status(ctx)
	if err != nil {
		return err
	}
	if status.Authorized {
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
			if _, err := client.Auth().PasswordWith(ctx, srpguard.LockedBuffer(buf)); err != nil {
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

type Auth interface {
	DoAuth(context.Context, *telegram.Client, *tg.UpdateDispatcher) error
}

func NewAuth(t AuthType) Auth {
	switch t {
	case Login:
		return new(loginAuth)
	case QR:
		return new(qrAuth)
	}

	return nil
}
