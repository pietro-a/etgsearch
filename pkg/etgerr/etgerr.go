package etgerr

import "github.com/go-faster/errors"

var (
	ErrConfig                      = errors.New("configuration error")
	ErrInvalidAppId                = errors.New("invalid app id")
	ErrAppHashNotSet               = errors.New("app hash not set")
	ErrAuthNotSet                  = errors.New("auth type not set")
	ErrInvalidPageSize             = errors.New("invalid page size")
	ErrInvalidDateFormat           = errors.New("invalid date format")
	ErrUnsupportedOutputFormat     = errors.New("unsupported output format")
	ErrOutput                      = errors.New("output error")
	ErrUnsupportedSortingType      = errors.New("unsupported sorting type")
	ErrUnsupportedSortingOrderType = errors.New("unsupported sorting order type")
	ErrUnsupportedChannelType      = errors.New("unsupported channel type")
	ErrUnsupportedMediaFilterMode  = errors.New("unsupported media filter mode")
)
