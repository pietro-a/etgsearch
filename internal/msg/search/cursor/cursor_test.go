package cursor

import (
	"testing"

	"github.com/gotd/td/tg"
	"github.com/pietro-a/etgsearch/internal/etgerr"
	"github.com/pietro-a/etgsearch/internal/testutil"
)

func TestNewSearchCursor(t *testing.T) {
	const (
		channelID       int64 = 123456789
		accessHash      int64 = 987654321
		channelUsername       = "test_channel"
		channelTitle          = "Test Channel"
		nextRate              = 54321
		message1ID            = 200
		message2ID            = 100
	)

	channel := testutil.TestChannel(
		channelID,
		accessHash,
		channelUsername,
		channelTitle,
	)
	channels := ChannelsMap{channelID: channel}

	raw := &tg.MessagesMessagesSlice{
		Messages: []tg.MessageClass{
			testutil.TestMessage(message1ID, 0, channelID, ""),
			testutil.TestMessage(message2ID, 0, channelID, ""),
		},
		NextRate: nextRate,
	}

	cur, err := NewSearchCursor(raw, channels, testutil.TestLogger())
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

func TestNewSearchCursorEmptyMessages(t *testing.T) {
	const (
		channelID       int64 = 123456789
		accessHash      int64 = 987654321
		channelUsername       = "test_channel"
		channelTitle          = "Test Channel"
		nextRate              = 12345
		message1ID            = 200
		message2ID            = 100
	)

	channel := testutil.TestChannel(
		channelID,
		accessHash,
		channelUsername,
		channelTitle,
	)
	channels := ChannelsMap{channelID: channel}

	raw := &tg.MessagesMessagesSlice{
		Messages: []tg.MessageClass{},
		NextRate: nextRate,
	}

	cur, err := NewSearchCursor(raw, channels, testutil.TestLogger())
	if err != nil {
		t.Fatalf("NewCursor() error = %v", err)
	}

	if cur != nil {
		t.Errorf("NewCursor() = %v, want nil", cur)
	}
}

func TestNewSearchCursorUnexpectedPeerType(t *testing.T) {
	const (
		channelID       int64 = 123456789
		accessHash      int64 = 987654321
		channelUsername       = "test_channel"
		channelTitle          = "Test Channel"
		messageID             = 100
		userID                = 123
	)

	channel := testutil.TestChannel(
		channelID,
		accessHash,
		channelUsername,
		channelTitle,
	)
	channels := ChannelsMap{channelID: channel}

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

	cur, err := NewSearchCursor(raw, channels, testutil.TestLogger())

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

func TestNewSearchCursorNoAccessHash(t *testing.T) {
	const (
		channelID int64 = 123456789
		nextRate        = 12345
		messageID int   = 100
	)

	channel := &tg.Channel{
		ID: channelID,
	}
	channels := ChannelsMap{channelID: channel}

	raw := testutil.TestMessagesSlice(nextRate, channel, testutil.TestMessage(messageID, 0, channelID, ""))

	cur, err := NewSearchCursor(raw, channels, testutil.TestLogger())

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
