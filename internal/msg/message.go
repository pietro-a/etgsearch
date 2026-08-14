package msg

import "time"

type SearchFloodInfo struct {
	QueryIsFree bool
	WaitTill    *time.Time
	TotalDaily  int
	Remains     int
	StarsAmount int64
}

type MessageRef struct {
	ID        int   `json:"id"`
	ChannelID int64 `json:"channelId"`
}

type Message struct {
	ID            int           `json:"id"`
	ChannelID     int64         `json:"channelId"`
	Channel       *Peer         `json:"channel,omitempty"`
	Date          time.Time     `json:"date"`
	Message       string        `json:"message"`
	Views         int           `json:"views"`
	ForwardedFrom *MessageRef   `json:"forwardedFrom,omitempty"`
	Forwarders    *[]MessageRef `json:"forwarders,omitempty"`
}
