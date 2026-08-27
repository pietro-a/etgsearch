package filter

import (
	"strings"

	"github.com/pietro-a/etgsearch/internal/msg"
)

// BlacklistFilter excludes messages originating from blacklisted channels and
// removes blacklisted forwarders from otherwise accepted messages.
type BlacklistFilter struct {
	blacklist map[int64]struct{}
}

// NewBlacklistFilter creates a filter that excludes the specified channels.
func NewBlacklistFilter(blacklist []string, channels map[int64]*msg.Peer) *BlacklistFilter {
	res := &BlacklistFilter{}

	channelNames := make(map[string]int64)
	for k, v := range channels {
		if v != nil && v.Username != nil {
			channelNames[*v.Username] = k
		}
	}
	res.blacklist = make(map[int64]struct{})
	for _, ch := range blacklist {
		if id, ok := channelNames[strings.TrimPrefix(strings.ToLower(ch), "@")]; ok {
			res.blacklist[id] = struct{}{}
		}
	}

	return res
}

// Filter returns the message if it passes the blacklist filter, or nil otherwise.
func (f *BlacklistFilter) Filter(m *msg.Message) *msg.Message {
	if _, blocked := f.blacklist[m.ChannelID]; blocked {
		return nil
	}

	if m.Forwarders != nil {
		filtered := (*m.Forwarders)[:0]
		for _, fwd := range *m.Forwarders {
			if _, blocked := f.blacklist[fwd.ChannelID]; !blocked {
				filtered = append(filtered, fwd)
			}
		}

		if len(filtered) == 0 {
			m.Forwarders = nil
		} else {
			m.Forwarders = &filtered
		}
	}

	return m
}
