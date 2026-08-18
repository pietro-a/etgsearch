package dedup

import (
	"testing"
	"time"

	"github.com/pietro-a/etgsearch/internal/msg"
)

func testMsg(id int, channelID int64) *msg.Message {
	return &msg.Message{
		ID:        id,
		ChannelID: channelID,
	}
}

func testMsgTextHash(id int, channelID int64, message string, hash [16]byte) *msg.Message {
	return &msg.Message{
		ID:        id,
		ChannelID: channelID,
		Message:   message,
		TextHash:  hash,
	}
}

func ref(id int, channelID int64) msg.MessageRef {
	return msg.MessageRef{
		ID:        id,
		ChannelID: channelID,
	}
}

func TestDedupMessagesForwardedChain(t *testing.T) {
	const channelID int64 = 100

	a := testMsg(1, channelID)
	b := testMsg(2, channelID)
	c := testMsg(3, channelID)
	d := testMsg(4, channelID)
	e := testMsg(5, channelID)

	b.ForwardedFrom = &msg.MessageRef{
		ID:        a.ID,
		ChannelID: a.ChannelID,
	}
	c.ForwardedFrom = &msg.MessageRef{
		ID:        b.ID,
		ChannelID: b.ChannelID,
	}
	d.ForwardedFrom = &msg.MessageRef{
		ID:        c.ID,
		ChannelID: c.ChannelID,
	}
	e.ForwardedFrom = &msg.MessageRef{
		ID:        a.ID,
		ChannelID: a.ChannelID,
	}

	got := DedupMessages([]*msg.Message{
		a, b, c, d, e,
	})

	if len(got) != 1 {
		t.Fatalf("len(result) = %d, want 1", len(got))
	}

	if got[0] != a {
		t.Fatalf("result[0] = %v, want original message A", got[0])
	}

	if a.Forwarders == nil {
		t.Fatal("A.Forwarders = nil, want forwarders")
	}

	want := map[msg.MessageRef]bool{
		ref(2, channelID): true,
		ref(3, channelID): true,
		ref(4, channelID): true,
		ref(5, channelID): true,
	}

	if len(*a.Forwarders) != len(want) {
		t.Fatalf(
			"len(A.Forwarders) = %d, want %d",
			len(*a.Forwarders),
			len(want),
		)
	}

	for _, gotRef := range *a.Forwarders {
		if !want[gotRef] {
			t.Errorf("unexpected forwarder: %+v", gotRef)
		}
		delete(want, gotRef)
	}

	if len(want) != 0 {
		t.Errorf("missing forwarders: %+v", want)
	}
}

func TestDedupMessagesNoTextHash(t *testing.T) {
	const (
		channelID    int64 = 100
		message1ID         = 101
		message2ID         = 102
		message1Text       = "message 1"
		message2Text       = "message 2"
	)

	a := testMsgTextHash(message1ID, channelID, message1Text, [16]byte{})
	b := testMsgTextHash(message2ID, channelID, message2Text, [16]byte{})

	got := DedupMessages([]*msg.Message{a, b})

	if len(got) != 2 {
		t.Fatalf("len(result) = %d, want 2", len(got))
	}

	for _, m := range got {
		if m.Forwarders != nil {
			t.Errorf("message %d has unexpected Forwarders: %v",
				m.ID, *m.Forwarders)
		}
	}
}

func TestDedupMessagesSimilar(t *testing.T) {
	const (
		channelID   int64 = 100
		message1ID        = 101
		message2ID        = 102
		messageText       = "message 1"
	)

	a := testMsgTextHash(message1ID, channelID, messageText, [16]byte{1})
	b := testMsgTextHash(message2ID, channelID, messageText, [16]byte{1})
	a.Date = time.Unix(1000, 0)
	b.Date = time.Unix(2000, 0)

	got := DedupMessages([]*msg.Message{a, b})

	if len(got) != 1 {
		t.Fatalf("len(result) = %d, want 1", len(got))
	}

	if got[0].ID != message1ID {
		t.Errorf("result.ID = %d, want %d", got[0].ID, message1ID)
	}

	if got[0].Forwarders == nil {
		t.Fatal("expected Forwarders")
	}

	if len(*got[0].Forwarders) != 1 {
		t.Fatalf("len(Forwarders) = %d, want 1", len(*got[0].Forwarders))
	}

	if (*got[0].Forwarders)[0].ID != message2ID {
		t.Errorf("Forwarders[0].ID = %d, want %d",
			(*got[0].Forwarders)[0].ID, message2ID)
	}
}

func TestDedupMessagesSimilarSameDate(t *testing.T) {
	const (
		channelID   int64 = 100
		message1ID        = 101
		message2ID        = 102
		messageText       = "message 1"
	)

	a := testMsgTextHash(message1ID, channelID, messageText, [16]byte{1})
	b := testMsgTextHash(message2ID, channelID, messageText, [16]byte{1})

	a.Date = time.Unix(1000, 0)
	b.Date = time.Unix(1000, 0)

	got := DedupMessages([]*msg.Message{a, b})

	if len(got) != 2 {
		t.Fatalf("len(result) = %d, want 2", len(got))
	}

	for _, m := range got {
		if m.Forwarders != nil {
			t.Errorf("message %d has unexpected Forwarders: %v",
				m.ID, *m.Forwarders)
		}
	}
}

func TestDedupMessagesForwardedOriginalMissing(t *testing.T) {
	const channelID int64 = 100

	m := testMsg(2, channelID)
	m.ForwardedFrom = &msg.MessageRef{
		ID:        1,
		ChannelID: channelID,
	}

	got := DedupMessages([]*msg.Message{m})

	if len(got) != 1 {
		t.Fatalf("len(result) = %d, want 1", len(got))
	}

	if got[0] != m {
		t.Fatal("message was unexpectedly removed")
	}

	if m.Forwarders != nil {
		t.Errorf("Forwarders = %v, want nil", *m.Forwarders)
	}
}
