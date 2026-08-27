package sort

import (
	"cmp"
	"slices"

	"github.com/pietro-a/etgsearch/internal/msg"
)

func fwdCount(m *msg.Message) int {
	if m.Forwarders == nil {
		return 0
	}
	return len(*m.Forwarders)
}

func messageIDCompare(a, b *msg.Message) int {
	if n := cmp.Compare(a.ChannelID, b.ChannelID); n != 0 {
		return n
	}
	return cmp.Compare(a.ID, b.ID)
}

// SortMessages sorts messages according to the specified field and order.
func SortMessages(msgList []*msg.Message, sorting SortingType, order SortingOrderType) {
	switch sorting {
	case Date:
		slices.SortFunc(msgList, func(a, b *msg.Message) int {
			if n := a.Date.Compare(b.Date); n != 0 {
				return n
			}
			return messageIDCompare(a, b)
		})
	case Views:
		slices.SortFunc(msgList, func(a, b *msg.Message) int {
			if n := cmp.Compare(a.Views, b.Views); n != 0 {
				return n
			}
			if n := a.Date.Compare(b.Date); n != 0 {
				return n
			}
			return messageIDCompare(a, b)
		})
	case Forwards:
		slices.SortFunc(msgList, func(a, b *msg.Message) int {
			if n := cmp.Compare(fwdCount(a), fwdCount(b)); n != 0 {
				return n
			}
			if n := a.Date.Compare(b.Date); n != 0 {
				return n
			}
			return messageIDCompare(a, b)
		})
	}

	if order == Desc {
		slices.Reverse(msgList)
	}
}
