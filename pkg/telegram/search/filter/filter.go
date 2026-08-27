package filter

import "github.com/pietro-a/etgsearch/internal/msg"

// Filter selects or rejects messages during search result processing.
type Filter interface {
	Filter(msg *msg.Message) *msg.Message
}

// FilterMessages applies a filter to a list of messages and returns the messages
// accepted by the filter.
func FilterMessages(srcList []*msg.Message, f Filter) []*msg.Message {
	dst := make([]*msg.Message, 0, len(srcList))

	for _, m := range srcList {
		fm := f.Filter(m)
		if fm == nil {
			continue
		}

		dst = append(dst, fm)
	}

	return dst
}
