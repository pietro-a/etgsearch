package filter

import (
	"github.com/pietro-a/etgsearch/internal/msg"
)

// MediaFilter includes or excludes messages according to their media type.
type MediaFilter struct {
	mediaFilter map[msg.MediaType]struct{}
	include     bool
}

// NewMediaFilter creates a media filter for the specified media types.
func NewMediaFilter(mediaFilter []msg.MediaType, include bool) *MediaFilter {
	res := &MediaFilter{}

	res.mediaFilter = make(map[msg.MediaType]struct{})
	for _, f := range mediaFilter {
		res.mediaFilter[f] = struct{}{}
	}
	res.include = include

	return res
}

func (f *MediaFilter) filterInclude(m *msg.Message) *msg.Message {
	if m.Media == nil {
		return nil
	}
	if len(*m.Media) == 0 {
		return nil
	}
	if _, ok := f.mediaFilter[(*m.Media)[0].Type]; ok {
		return m
	}

	return nil
}

func (f *MediaFilter) filterExclude(m *msg.Message) *msg.Message {
	if m.Media == nil {
		return m
	}
	if len(*m.Media) == 0 {
		return m
	}
	if _, ok := f.mediaFilter[(*m.Media)[0].Type]; ok {
		return nil
	}

	return m
}

// Filter returns the message if its media type satisfies the filter, or nil otherwise.
func (f *MediaFilter) Filter(m *msg.Message) *msg.Message {
	if f.include {
		return f.filterInclude(m)
	}

	return f.filterExclude(m)
}
