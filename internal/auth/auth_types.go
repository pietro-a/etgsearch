package auth

import (
	"strings"

	"github.com/pietro-a/etgsearch/internal/etgerr"
)

type AuthType int64

const (
	Unknown AuthType = iota
	QR
	Login
)

func NewAuthType(s string) (AuthType, error) {
	switch strings.ToLower(s) {
	case "qr":
		return QR, nil
	case "login":
		return Login, nil
	default:
		return Unknown, etgerr.ErrUnsupportedAuthType
	}
}
