package filter

import (
	"strings"

	"github.com/pietro-a/etgsearch/internal/msg"
)

type BlacklistFilter struct {
	blacklist map[int64]struct{}
}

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
