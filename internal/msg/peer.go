package msg

import "github.com/google/uuid"

type ProfilePhoto struct {
	HasVideo      bool   `json:"hasVideo"`
	StrippedThumb []byte `json:"strippedThumb"`
	PhotoID       int64  `json:"photoId"`
	DC            int    `json:"DC"`
}

type Name struct {
	FirstName string `json:"firstName"`
	LastName  string `json:"lastName"`
}

type Peer struct {
	Username       *string       `json:"username,omitempty"`
	Name           *Name         `json:"name,omitempty"`
	Title          *string       `json:"title,omitempty"`
	Photo          *ProfilePhoto `json:"profilePhoto,omitempty"`
	ProfilePhotoID uuid.UUID     `json:"-"`
	ID             int64         `json:"-"`
	AccessHash     int64         `json:"-"`
}
