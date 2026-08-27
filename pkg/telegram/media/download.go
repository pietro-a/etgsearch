package media

import (
	"bytes"
	"context"
	"io"
	"log/slog"

	"github.com/gotd/td/telegram/downloader"
	"github.com/gotd/td/tg"
	"github.com/pietro-a/etgsearch/internal/config"
	"github.com/pietro-a/etgsearch/internal/msg"
	"github.com/pietro-a/etgsearch/pkg/etgerr"
	"github.com/pietro-a/etgsearch/pkg/telegram"
)

const (
	chunkSize = 512 * 1024

	unknownMimeType = "application/octet-stream"
	jpegMimeType    = "image/jpeg"
	gifMimeType     = "image/gif"
	pngMimeType     = "image/png"
	pdfMimeType     = "application/pdf"
	mp3MimeType     = "audio/mpeg"
	movMimeType     = "video/quicktime"
	mp4MimeType     = "video/mp4"
	webpMimeType    = "image/webp"

	defaultPhotoMimeType = jpegMimeType
)

type telegramFileAPI interface {
	downloader.Client
}

type byteWriterAt struct {
	buf []byte
}

func (w *byteWriterAt) WriteAt(p []byte, off int64) (int, error) {
	if off < 0 || off >= int64(len(w.buf)) {
		return 0, io.EOF
	}

	n := copy(w.buf[off:], p)
	if n != len(p) {
		return n, io.ErrShortBuffer
	}

	return n, nil
}

type limitedWriter struct {
	w     io.Writer
	limit int64
	n     int64
}

func (w *limitedWriter) Write(p []byte) (int, error) {
	if w.n+int64(len(p)) > w.limit {
		return 0, etgerr.ErrMediaTooBig
	}

	n, err := w.w.Write(p)
	w.n += int64(n)
	return n, err
}

func parseReturnedType(r tg.StorageFileTypeClass) string {
	switch r.(type) {
	case *tg.StorageFileUnknown:
		return unknownMimeType
	case *tg.StorageFileJpeg:
		return jpegMimeType
	case *tg.StorageFileGif:
		return gifMimeType
	case *tg.StorageFilePng:
		return pngMimeType
	case *tg.StorageFilePdf:
		return pdfMimeType
	case *tg.StorageFileMp3:
		return mp3MimeType
	case *tg.StorageFileMov:
		return movMimeType
	case *tg.StorageFileMp4:
		return mp4MimeType
	case *tg.StorageFileWebp:
		return webpMimeType
	}

	return ""
}

// DownloadMedia downloads the specified Telegram media using the given session.
func DownloadMedia(media msg.Media, sessionName string, logger *slog.Logger) (*msg.MediaDownload, error) {
	cfg := config.GetConfig()
	switch {
	case media.Size == nil:
		return nil, etgerr.ErrInvalidMediaSize
	case *media.Size > cfg.Server.MaxMediaSize.Bytes():
		return nil, etgerr.ErrMediaTooBig
	}

	telegram := telegram.New(sessionName, context.Background(), logger)
	var res *msg.MediaDownload

	err := telegram.Run(func(ctx context.Context) error {
		var err error
		res, err = downloadMedia(ctx, telegram.TelegramAPI(), media)
		return err
	})
	if err != nil {
		return nil, err
	}

	return res, nil
}

func downloadMedia(ctx context.Context, api telegramFileAPI, media msg.Media) (*msg.MediaDownload, error) {
	var location tg.InputFileLocationClass
	res := new(msg.MediaDownload)

	switch media.Type {
	case msg.MediaPhoto:
		location = &tg.InputPhotoFileLocation{
			ID:            media.Access.ID,
			AccessHash:    media.Access.AccessHash,
			FileReference: media.Access.FileReference,
			ThumbSize:     media.Access.ThumbSize,
		}
		res.MimeType = defaultPhotoMimeType
	case msg.MediaImage, msg.MediaVideo, msg.MediaAudio, msg.MediaVoice, msg.MediaDocument:
		location = &tg.InputDocumentFileLocation{
			ID:            media.Access.ID,
			AccessHash:    media.Access.AccessHash,
			FileReference: media.Access.FileReference,
			ThumbSize:     media.Access.ThumbSize,
		}
	default:
		return nil, etgerr.ErrUnsupportedMediaType
	}

	if media.MimeType != nil && *media.MimeType != "" {
		res.MimeType = *media.MimeType
	}

	buf := make([]byte, *media.Size)
	out := &byteWriterAt{buf: buf}
	rawFileType, err := downloader.NewDownloader().
		WithAllowCDN(true).
		WithPartSize(chunkSize).
		Download(api, location).
		Parallel(ctx, out)
	if err != nil {
		return nil, err
	}

	if res.MimeType == "" {
		mime := parseReturnedType(rawFileType)
		if mime != "" {
			res.MimeType = mime
		}
	}

	res.Data = buf
	if res.MimeType == "" {
		res.MimeType = unknownMimeType
	}

	return res, nil
}

// DownloadProfilePhoto downloads the profile photo of the specified Telegram peer using the given session.
func DownloadProfilePhoto(peer msg.Peer, sessionName string, logger *slog.Logger) (*msg.MediaDownload, error) {
	telegram := telegram.New(sessionName, context.Background(), logger)
	var res *msg.MediaDownload

	err := telegram.Run(func(ctx context.Context) error {
		var err error
		res, err = downloadProfilePhoto(ctx, telegram.TelegramAPI(), peer)
		return err
	})
	if err != nil {
		return nil, err
	}

	return res, nil
}

func downloadProfilePhoto(ctx context.Context, api telegramFileAPI, peer msg.Peer) (*msg.MediaDownload, error) {
	cfg := config.GetConfig()
	if peer.Photo == nil {
		return nil, nil
	}

	channel := &tg.InputPeerChannel{
		ChannelID:  peer.ID,
		AccessHash: peer.AccessHash,
	}
	location := &tg.InputPeerPhotoFileLocation{
		Big:     true,
		Peer:    channel,
		PhotoID: peer.Photo.PhotoID,
	}

	res := new(msg.MediaDownload)

	var buf bytes.Buffer
	out := &limitedWriter{
		w:     &buf,
		limit: cfg.Server.MaxMediaSize.Bytes(),
	}
	rawFileType, err := downloader.NewDownloader().
		WithAllowCDN(true).
		WithPartSize(chunkSize).
		Download(api, location).
		Stream(ctx, out)
	if err != nil {
		return nil, err
	}

	mime := parseReturnedType(rawFileType)
	if mime != "" {
		res.MimeType = mime
	}

	res.Data = buf.Bytes()
	if res.MimeType == "" {
		res.MimeType = unknownMimeType
	}

	return res, nil
}
