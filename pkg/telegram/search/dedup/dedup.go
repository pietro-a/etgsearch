package dedup

import (
	"time"

	"github.com/pietro-a/etgsearch/internal/msg"
	"github.com/pietro-a/etgsearch/internal/util"
)

type dedupMsg struct {
	uniqueMsg map[msg.MessageRef]*msg.Message
	parents   map[msg.MessageRef][]msg.MessageRef
	children  map[msg.MessageRef]msg.MessageRef
}

const mediaDurationDelta = 2 * time.Second

func textDup(a, b *msg.Message) bool {
	if a.TextHash == [16]byte{} || b.TextHash == [16]byte{} {
		return false
	}
	return a.TextHash == b.TextHash
}

func mediaDup(a, b *[]msg.Media) bool {
	if a == nil && b == nil {
		return true
	}
	if a == nil || b == nil {
		return false
	}
	if len(*a) != len(*b) {
		return false
	}

	for i := range *a {
		x, y := (*a)[i], (*b)[i]

		if x.Type != y.Type {
			return false
		}

		if x.Size == nil || y.Size == nil || *x.Size != *y.Size {
			return false
		}

		switch x.Type {
		case msg.MediaPhoto, msg.MediaImage, msg.MediaVideo:
			if x.Width == nil || y.Width == nil || *x.Width != *y.Width {
				return false
			}
			if x.Height == nil || y.Height == nil || *x.Height != *y.Height {
				return false
			}
		}

		switch x.Type {
		case msg.MediaVideo, msg.MediaAudio, msg.MediaVoice:
			if x.Duration == nil || y.Duration == nil {
				return false
			}
			if !util.CmpDelta(*x.Duration, *y.Duration, mediaDurationDelta) {
				return false
			}
		}
	}

	return true
}

func initDedupMsg(srcList []*msg.Message) *dedupMsg {
	res := new(dedupMsg)
	res.uniqueMsg = make(map[msg.MessageRef]*msg.Message)
	res.parents = make(map[msg.MessageRef][]msg.MessageRef)
	res.children = make(map[msg.MessageRef]msg.MessageRef)

	for _, m := range srcList {
		k := msg.MessageRef{
			ID:        m.ID,
			ChannelID: m.ChannelID,
		}
		if _, ok := res.uniqueMsg[k]; !ok {
			res.uniqueMsg[k] = m
		}
	}

	return res
}

func (d dedupMsg) dedupForwarded(k msg.MessageRef, m *msg.Message) {
	if m.ForwardedFrom == nil {
		return
	}

	origKey := msg.MessageRef{
		ID:        m.ForwardedFrom.ID,
		ChannelID: m.ForwardedFrom.ChannelID,
	}

	if _, ok := d.uniqueMsg[origKey]; !ok {
		return
	}

	d.parents[origKey] = append(d.parents[origKey], k)
	d.children[k] = origKey
}

func (d dedupMsg) dedupSimilar(k msg.MessageRef, m *msg.Message) {
	for origKey, origMsg := range d.uniqueMsg {
		if origKey == k {
			continue
		}
		if !textDup(origMsg, m) || !mediaDup(origMsg.Media, m.Media) {
			continue
		}
		if !origMsg.Date.Before(m.Date) {
			continue
		}

		d.parents[origKey] = append(d.parents[origKey], k)
		d.children[k] = origKey

		return
	}

}

func (d dedupMsg) dedupFinalize() {
	for ref, message := range d.uniqueMsg {
		if _, ok := d.children[ref]; ok {
			continue
		}

		var forwarders []msg.MessageRef

		for _, child := range d.parents[ref] {
			stack := []msg.MessageRef{child}
			visited := make(map[msg.MessageRef]struct{})

			for len(stack) > 0 {
				last := len(stack) - 1
				child := stack[last]
				stack = stack[:last]

				if _, ok := visited[child]; ok {
					continue
				}
				visited[child] = struct{}{}

				forwarders = append(forwarders, child)
				stack = append(stack, d.parents[child]...)
			}
		}

		if len(forwarders) > 0 {
			message.Forwarders = &forwarders
		}
	}

	for ref := range d.children {
		delete(d.uniqueMsg, ref)
	}
}

func (d dedupMsg) messages() []*msg.Message {
	dstList := make([]*msg.Message, 0, len(d.uniqueMsg))
	for _, m := range d.uniqueMsg {
		dstList = append(dstList, m)
	}

	return dstList
}

// DedupMessages removes duplicate and forwarded messages from the supplied list.
// When possible, forwarded messages are associated with their original message
// as forwarders.
func DedupMessages(srcList []*msg.Message) []*msg.Message {
	dedup := initDedupMsg(srcList)

	for k, m := range dedup.uniqueMsg {
		dedup.dedupForwarded(k, m)
	}
	dedup.dedupFinalize()

	for k, m := range dedup.uniqueMsg {
		dedup.dedupSimilar(k, m)
	}
	dedup.dedupFinalize()

	return dedup.messages()
}
