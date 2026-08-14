package dedup

import (
	"github.com/pietro-a/etgsearch/internal/msg"
)

type dedupMsg struct {
	uniqueMsg map[msg.MessageRef]*msg.Message
	parents   map[msg.MessageRef][]msg.MessageRef
	children  map[msg.MessageRef]msg.MessageRef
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

func DedupMessages(srcList []*msg.Message) []*msg.Message {
	dedup := initDedupMsg(srcList)

	for k, m := range dedup.uniqueMsg {
		dedup.dedupForwarded(k, m)
		dedup.dedupSimilar(k, m)
	}

	dedup.dedupFinalize()

	return dedup.messages()
}
