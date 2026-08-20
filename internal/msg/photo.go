package msg

import (
	"github.com/google/uuid"
	"github.com/gotd/td/tg"
)

type photoSize struct {
	w, h, size int
}

func parsePhotoSize(photo *tg.Photo) (*int, *int, *int64, string) {
	sizes := make(map[string]photoSize)
	rawSizes := photo.GetSizes()
	for _, rawSize := range rawSizes {
		var ps photoSize
		switch size := rawSize.(type) {
		case *tg.PhotoSize:
			ps.size = size.GetSize()
			ps.w = size.GetW()
			ps.h = size.GetH()
		case *tg.PhotoSizeProgressive:
			s := size.GetSizes()
			if len(sizes) == 0 {
				continue
			}
			ps.size = s[len(s)-1]
			ps.w = size.GetW()
			ps.h = size.GetH()
		default:
			continue
		}
		sizes[rawSize.GetType()] = ps
	}

	sizeTypes := []string{"w", "y", "x", "m", "s"}
	for _, t := range sizeTypes {
		if s, ok := sizes[t]; ok {
			s64 := int64(s.size)
			return &s.w, &s.h, &s64, t
		}
	}

	return nil, nil, nil, ""
}

func ParsePhoto(item *tg.MessageMediaPhoto) *Media {
	rawPhoto, ok := item.GetPhoto()
	if !ok {
		return nil
	}
	res := new(Media)

	switch photo := rawPhoto.(type) {
	case *tg.Photo:
		res.Type = MediaPhoto
		res.Width, res.Height, res.Size, res.Access.ThumbSize = parsePhotoSize(photo)

		res.Access.ID = photo.GetID()
		res.Access.AccessHash = photo.GetAccessHash()
		res.Access.FileReference = photo.GetFileReference()
		res.Access.DC = photo.GetDCID()
		res.MediaID = uuid.New()
	default:
		return nil
	}

	return res
}
