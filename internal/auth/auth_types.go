package auth

import (
	"strings"

	"github.com/pietro-a/etgsearch/internal/etgerr"
)

type AuthType int

const (
	UnknownAuth AuthType = iota
	QR
	Login
	API // Used internally
)

func NewAuthType(s string) (AuthType, error) {
	switch strings.ToLower(s) {
	case "qr":
		return QR, nil
	case "login":
		return Login, nil
	default:
		return UnknownAuth, etgerr.ErrUnsupportedAuthType
	}
}
