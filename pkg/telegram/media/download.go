package media

import (
	"context"
	"io"
	"log/slog"

	"github.com/gotd/td/telegram/downloader"
	"github.com/gotd/td/tg"
	"github.com/pietro-a/etgsearch/internal/msg"
	"github.com/pietro-a/etgsearch/pkg/config"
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

func Download(media msg.Media, sessionName string, logger *slog.Logger) (*msg.MediaDownload, error) {
	cfg := config.GetConfig()
	switch {
	case media.Size == nil:
		return nil, etgerr.ErrInvalidMediaSize
	case *media.Size > int64(cfg.Server.MaxMediaSize):
		return nil, etgerr.ErrMediaTooBig
	}

	telegram := telegram.New(sessionName, context.Background(), logger)
	var res *msg.MediaDownload

	err := telegram.Run(func(ctx context.Context) error {
		var err error
		res, err = download(ctx, telegram.TelegramAPI(), media, logger)
		return err
	})
	if err != nil {
		return nil, err
	}

	return res, nil
}

func download(ctx context.Context, api telegramFileAPI, media msg.Media, logger *slog.Logger) (*msg.MediaDownload, error) {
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
		switch rawFileType.(type) {
		case *tg.StorageFileUnknown:
			res.MimeType = unknownMimeType
		case *tg.StorageFileJpeg:
			res.MimeType = jpegMimeType
		case *tg.StorageFileGif:
			res.MimeType = gifMimeType
		case *tg.StorageFilePng:
			res.MimeType = pngMimeType
		case *tg.StorageFilePdf:
			res.MimeType = pdfMimeType
		case *tg.StorageFileMp3:
			res.MimeType = mp3MimeType
		case *tg.StorageFileMov:
			res.MimeType = movMimeType
		case *tg.StorageFileMp4:
			res.MimeType = mp4MimeType
		case *tg.StorageFileWebp:
			res.MimeType = webpMimeType
		}
	}

	res.Data = buf
	if res.MimeType == "" {
		res.MimeType = unknownMimeType
	}

	return res, nil
}
