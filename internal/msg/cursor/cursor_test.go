package cursor

import (
	"testing"

	"github.com/gotd/td/tg"
	"github.com/pietro-a/etgsearch/internal/etgerr"
	"github.com/pietro-a/etgsearch/internal/testutil"
)

func TestNewCursor(t *testing.T) {
	const (
		channelID  int64 = 123456789
		accessHash int64 = 987654321
		nextRate         = 54321
		message1ID       = 200
		message2ID       = 100
	)

	raw := &tg.MessagesMessagesSlice{
		Messages: []tg.MessageClass{
			testutil.TestMessage(message1ID, 0, channelID, ""),
			testutil.TestMessage(message2ID, 0, channelID, ""),
		},
		Chats: []tg.ChatClass{
			testutil.TestChannel(channelID, accessHash, "", ""),
		},
		NextRate: nextRate,
	}

	cur, err := NewCursor(raw, testutil.TestLogger())
	if err != nil {
		t.Fatalf("NewCursor() error = %v", err)
	}

	if cur == nil {
		t.Fatal("NewCursor() returned nil")
	}

	if got, want := cur.OffsetRate, nextRate; got != want {
		t.Errorf("OffsetRate = %d, want %d", got, want)
	}

	if got, want := cur.OffsetId, message2ID; got != want {
		t.Errorf("OffsetID = %d, want %d", got, want)
	}

	peer, ok := cur.OffsetPeer.(*tg.InputPeerChannel)
	if !ok {
		t.Fatalf(
			"OffsetPeer type = %T, want *tg.InputPeerChannel",
			cur.OffsetPeer,
		)
	}

	if got, want := peer.ChannelID, channelID; got != want {
		t.Errorf("ChannelID = %d, want %d", got, want)
	}

	if got, want := peer.AccessHash, accessHash; got != want {
		t.Errorf("AccessHash = %d, want %d", got, want)
	}
}

func TestNewCursorEmptyMessages(t *testing.T) {
	const (
		nextRate = 12345
	)

	raw := &tg.MessagesMessagesSlice{
		Messages: []tg.MessageClass{},
		NextRate: nextRate,
	}

	cur, err := NewCursor(raw, testutil.TestLogger())
	if err != nil {
		t.Fatalf("NewCursor() error = %v", err)
	}

	if cur != nil {
		t.Errorf("NewCursor() = %v, want nil", cur)
	}
}

func TestNewCursorUnexpectedPeerType(t *testing.T) {
	const (
		messageID = 100
		userID    = 123
	)

	raw := &tg.MessagesMessagesSlice{
		Messages: []tg.MessageClass{
			&tg.Message{
				ID: messageID,
				PeerID: &tg.PeerUser{
					UserID: userID,
				},
			},
		},
	}

	cur, err := NewCursor(raw, testutil.TestLogger())

	if cur != nil {
		t.Errorf("cursor = %v, want nil", cur)
	}

	if err != etgerr.ErrUnexpectedPeerType {
		t.Errorf(
			"error = %v, want %v",
			err,
			etgerr.ErrUnexpectedPeerType,
		)
	}
}

func TestNewCursorPeerNotFound(t *testing.T) {
	const (
		channelID int64 = 123456789
		messageID int   = 100
	)

	raw := &tg.MessagesMessagesSlice{
		Messages: []tg.MessageClass{
			testutil.TestMessage(messageID, 0, channelID, ""),
		},
		Chats: []tg.ChatClass{},
	}

	cur, err := NewCursor(raw, testutil.TestLogger())

	if cur != nil {
		t.Errorf("cursor = %v, want nil", cur)
	}

	if err != etgerr.ErrPeerNotFound {
		t.Errorf(
			"error = %v, want %v",
			err,
			etgerr.ErrPeerNotFound,
		)
	}
}

func TestNewCursorNoAccessHash(t *testing.T) {
	const (
		nextRate        = 12345
		channelID int64 = 123456789
		messageID int   = 100
	)

	channel := &tg.Channel{
		ID: channelID,
	}

	raw := testutil.TestMessagesSlice(nextRate, channel, testutil.TestMessage(messageID, 0, channelID, ""))

	cur, err := NewCursor(raw, testutil.TestLogger())

	if cur != nil {
		t.Errorf("cursor = %v, want nil", cur)
	}

	if err != etgerr.ErrNoAccessHash {
		t.Errorf(
			"error = %v, want %v",
			err,
			etgerr.ErrNoAccessHash,
		)
	}
}
