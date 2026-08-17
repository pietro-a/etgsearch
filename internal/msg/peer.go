package msg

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
	Username   string       `json:"username"`
	Name       *Name        `json:"name,omitempty"`
	Title      *string      `json:"title,omitempty"`
	Photo      ProfilePhoto `json:"profilePhoto"`
	AccessHash int64        `json:"-"`
}
