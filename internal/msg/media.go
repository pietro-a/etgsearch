package msg

import (
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/pietro-a/etgsearch/internal/etgerr"
)

type MediaType string

const (
	UnknownMedia  MediaType = "unknown"
	MediaPhoto    MediaType = "photo"
	MediaImage    MediaType = "image"
	MediaVideo    MediaType = "video"
	MediaAudio    MediaType = "audio"
	MediaVoice    MediaType = "voice"
	MediaDocument MediaType = "document"
)

type MediaAccess struct {
	ID            int64  `json:"id"`
	AccessHash    int64  `json:"accessHash"`
	FileReference []byte `json:"fileReference"`
	DC            int    `json:"DC"`
	ThumbSize     string `json:"thumbSize"`
}

type Media struct {
	Type     MediaType `json:"type"`
	MimeType *string   `json:"mimeType,omitempty"`
	Size     *int64    `json:"size,omitempty"`

	Filename *string `json:"filename,omitempty"`

	Width    *int           `json:"width,omitempty"`
	Height   *int           `json:"height,omitempty"`
	Duration *time.Duration `json:"duration,omitempty"`

	VideoCodec *string `json:"videoCodec,omitempty"`

	Performer *string `json:"performer,omitempty"`
	Title     *string `json:"title,omitempty"`

	Access  MediaAccess `json:"access"`
	MediaID uuid.UUID   `json:"-"`
}

type MediaDownload struct {
	MimeType string
	Data     []byte
}

func NewMediaType(s string) (MediaType, error) {
	switch strings.ToLower(s) {
	case "photo":
		return MediaPhoto, nil
	case "image":
		return MediaImage, nil
	case "video":
		return MediaVideo, nil
	case "audio":
		return MediaAudio, nil
	case "voice":
		return MediaVoice, nil
	case "document":
		return MediaDocument, nil
	default:
		return UnknownMedia, etgerr.ErrUnsupportedMediaType
	}
}
