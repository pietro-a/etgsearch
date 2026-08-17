package filter

import "github.com/pietro-a/etgsearch/internal/msg"

type Filter interface {
	Filter(msg *msg.Message) *msg.Message
}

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
