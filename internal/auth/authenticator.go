package auth

import (
	"context"
	"fmt"
	"regexp"

	"github.com/gotd/td/telegram/auth"
	"github.com/gotd/td/tg"
	"github.com/pietro-a/etgsearch/internal/etgerr"
)

var rePhoneNumber = regexp.MustCompile(`^\+[[:digit:]]+$`)

type Authenticator struct {
	PhoneNumber string
}

func verifyPhoneNumber(phoneNumber string) bool {
	return rePhoneNumber.MatchString(phoneNumber)
}

func NewAuthenticator(phoneNumber string) *Authenticator {
	if !verifyPhoneNumber(phoneNumber) {
		phoneNumber = ""
	}
	a := &Authenticator{
		PhoneNumber: phoneNumber,
	}
	return a
}

func (a *Authenticator) SignUp(ctx context.Context) (auth.UserInfo, error) {
	return auth.UserInfo{}, etgerr.ErrMethodNotImplemented
}

func (a *Authenticator) AcceptTermsOfService(ctx context.Context, tos tg.HelpTermsOfService) error {
	return &auth.SignUpRequired{TermsOfService: tos}
}

func (a *Authenticator) Code(ctx context.Context, sentCode *tg.AuthSentCode) (string, error) {
	fmt.Print("code: ")
	return readLine()
}

func (a *Authenticator) Phone(_ context.Context) (string, error) {
	if a.PhoneNumber != "" {
		return a.PhoneNumber, nil
	}

	var phoneNumber string
	for {
		fmt.Print("phone in international format (e.g. +1234567890): ")
		p, err := readLine()
		if err != nil {
			return "", err
		}
		if verifyPhoneNumber(p) {
			phoneNumber = p
			break
		}
	}

	return phoneNumber, nil
}

func (a *Authenticator) Password(_ context.Context) (string, error) {
	fmt.Print("password: ")
	return readPassword()
}
