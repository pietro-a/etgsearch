package etgerr

import "github.com/go-faster/errors"

var (
	ErrMethodNotImplemented  = errors.New("method not implemented")
	ErrUnexpectedMsgListType = errors.New("unexpected messages list type")
	ErrUnexpectedMessageType = errors.New("unexpected message type")
	ErrUnexpectedPeerType    = errors.New("unexpected peer type")
	ErrPeerNotFound          = errors.New("peer not found")
	ErrNoAccessHash          = errors.New("access hash not set")
	ErrUnsupportedAuthType   = errors.New("unsupported auth type")
	ErrUnsupportedMediaType  = errors.New("unsupported media type")
	ErrInvalidPhoneNumber    = errors.New("invalid phone number format")
	ErrMediaNotFound         = errors.New("media not found")
	ErrAuthSessionNotFound   = errors.New("auth session not found")
	ErrAuthSessionFailed     = errors.New("auth session failed")
	ErrAuthSessionFinished   = errors.New("auth session finished")
	ErrInvalidAuthTimeout    = errors.New("invalid auth session timeout")
	ErrAuthIncorrectPassword = errors.New("incorrect password")
	ErrAuthIncorrectState    = errors.New("incorrect auth state")
)
