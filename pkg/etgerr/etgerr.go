package etgerr

import "github.com/go-faster/errors"

var (
	// ErrInvalidAppId indicates that the Telegram application ID is invalid.
	ErrInvalidAppId = errors.New("invalid app id")
	// ErrAppHashNotSet indicates that the Telegram application hash is not configured.
	ErrAppHashNotSet = errors.New("app hash not set")
	// ErrAuthNotSet indicates that the authentication type is not configured.
	ErrAuthNotSet = errors.New("auth type not set")
	// ErrInvalidPageSize indicates that the requested page size is invalid.
	ErrInvalidPageSize = errors.New("invalid page size")
	// ErrInvalidDateFormat indicates that a date has an invalid format.
	ErrInvalidDateFormat = errors.New("invalid date format")
	// ErrUnsupportedOutputFormat indicates that the requested output format is not supported.
	ErrUnsupportedOutputFormat = errors.New("unsupported output format")
	// ErrNotAuthorized indicates that the Telegram session is not authorized.
	ErrNotAuthorized = errors.New("not authorized")
	// ErrOutput indicates an error while producing output.
	ErrOutput = errors.New("output error")
	// ErrUnsupportedSortingType indicates that the requested sorting type is not supported.
	ErrUnsupportedSortingType = errors.New("unsupported sorting type")
	// ErrUnsupportedSortingOrderType indicates that the requested sorting order is not supported.
	ErrUnsupportedSortingOrderType = errors.New("unsupported sorting order type")
	// ErrUnsupportedMediaFilterMode indicates that the requested media filter mode is not supported.
	ErrUnsupportedMediaFilterMode = errors.New("unsupported media filter mode")
	// ErrInvalidMediaSize indicates that media has no valid size.
	ErrInvalidMediaSize = errors.New("invalid media size")
	// ErrMediaTooBig indicates that media exceeds the configured download size limit.
	ErrMediaTooBig = errors.New("media too big to download")
	// ErrUnsupportedMediaType indicates that the media type is not supported.
	ErrUnsupportedMediaType = errors.New("unsupported media type")
	// ErrMethodNotImplemented indicates that the requested method is not implemented.
	ErrMethodNotImplemented = errors.New("method not implemented")
	// ErrUnsupportedChannelType indicates that an unsupported Telegram channel type was encountered.
	ErrUnsupportedChannelType = errors.New("unsupported channel type")
	// ErrUnexpectedMsgListType indicates that an unexpected Telegram messages type was received.
	ErrUnexpectedMsgListType = errors.New("unexpected messages list type")
	// ErrUnexpectedMessageType indicates that an unexpected Telegram message type was received.
	ErrUnexpectedMessageType = errors.New("unexpected message type")
	// ErrUnexpectedPeerType indicates that an unexpected Telegram peer type was received.
	ErrUnexpectedPeerType = errors.New("unexpected peer type")
	// ErrPeerNotFound indicates that the requested peer was not found.
	ErrPeerNotFound = errors.New("peer not found")
	// ErrNoAccessHash indicates that a Telegram peer has no access hash.
	ErrNoAccessHash = errors.New("access hash not set")
	// ErrUnsupportedAuthType indicates that the requested authentication type is not supported.
	ErrUnsupportedAuthType = errors.New("unsupported auth type")
	// ErrInvalidPhoneNumber indicates that the phone number has an invalid format.
	ErrInvalidPhoneNumber = errors.New("invalid phone number format")
	// ErrMediaNotFound indicates that the requested media was not found.
	ErrMediaNotFound = errors.New("media not found")
	// ErrDBBucketNotFound indicates that the requested database bucket was not found.
	ErrDBBucketNotFound = errors.New("database bucket not found")
	// ErrAuthSessionNotFound indicates that the requested authentication session was not found.
	ErrAuthSessionNotFound = errors.New("auth session not found")
	// ErrAuthSessionFailed indicates that an authentication session has failed.
	ErrAuthSessionFailed = errors.New("auth session failed")
	// ErrAuthSessionFinished indicates that an authentication session has finished.
	ErrAuthSessionFinished = errors.New("auth session finished")
	// ErrAuthIncorrectPassword indicates that the supplied Telegram password is incorrect.
	ErrAuthIncorrectPassword = errors.New("incorrect password")
	// ErrAuthIncorrectState indicates that an authentication session is in an unexpected state.
	ErrAuthIncorrectState = errors.New("incorrect auth state")
	// ErrInvalidSessionFile indicates that a Telegram session file is invalid.
	ErrInvalidSessionFile = errors.New("invalid session file")
)
