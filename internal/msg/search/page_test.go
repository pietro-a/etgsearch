package search

import (
	"testing"
	"time"

	"github.com/gotd/td/tg"
	"github.com/pietro-a/etgsearch/internal/etgerr"
	"github.com/pietro-a/etgsearch/internal/testutil"
)

func TestNewPageMessages(t *testing.T) {
	const (
		channelID       int64 = 123456789
		accessHash      int64 = 987654321
		channelUsername       = "test_channel"
		channelTitle          = "Test Channel"
		messageID             = 123
		messageText           = "test message"
	)

	date := time.Unix(1783143215, 0).UTC()

	channel := testutil.TestChannel(
		channelID,
		accessHash,
		channelUsername,
		channelTitle,
	)
	raw := testutil.TestMessages(
		channel,
		testutil.TestMessage(messageID, int(date.Unix()), channelID, messageText),
	)

	page, err := NewSearchPage(raw, testutil.TestLogger())
	if err != nil {
		t.Fatalf("NewPage() error = %v", err)
	}

	if page == nil {
		t.Fatal("NewPage() returned nil page")
	}

	if got, want := len(page.Messages), 1; got != want {
		t.Fatalf("len(page.Messages) = %d, want %d", got, want)
	}

	got := page.Messages[0]

	if got == nil {
		t.Fatal("page.Messages[0] = nil")
	}

	if got.ID != messageID {
		t.Errorf("message.ID = %d, want %d", got.ID, messageID)
	}

	if got.Date != date {
		t.Errorf("message.Date = %v, want %v", got.Date, date)
	}

	if got.Message != messageText {
		t.Errorf("message.Message = %q, want %q", got.Message, messageText)
	}

	if page.Cursor != nil {
		t.Errorf("page.Cursor = %v, want nil", page.Cursor)
	}
}

func TestNewSearchPageSkipsMessageWithoutChannel(t *testing.T) {
	const (
		channelID   int64 = 123456789
		messageID         = 123
		messageText       = "test message"
	)

	raw := testutil.TestMessages(
		nil,
		testutil.TestMessage(messageID, 0, channelID, messageText),
	)

	page, err := NewSearchPage(raw, testutil.TestLogger())
	if err != nil {
		t.Fatalf("NewSearchPage() error = %v", err)
	}

	if got, want := len(page.Messages), 0; got != want {
		t.Errorf("len(page.Messages) = %d, want %d", got, want)
	}
}

func TestNewPageIgnoresUnsupportedMessages(t *testing.T) {
	const (
		emptyMessageID = 123
		messageID      = 456
		messageText    = "test message"
	)

	raw := testutil.TestMessages(
		nil,
		testutil.TestEmptyMessage(emptyMessageID),
		testutil.TestMessage(messageID, 0, 0, messageText),
	)

	page, err := NewSearchPage(raw, testutil.TestLogger())
	if err != nil {
		t.Fatalf("NewPage() error = %v", err)
	}

	if got, want := len(page.Messages), 1; got != want {
		t.Fatalf("len(page.Messages) = %d, want %d", got, want)
	}

	if got, want := page.Messages[0].ID, messageID; got != want {
		t.Errorf("message.ID = %d, want %d", got, want)
	}
}

func TestNewPageMessagesSliceCreatesCursor(t *testing.T) {
	const (
		channelID        int64 = 123456789
		accessHash       int64 = 987654321
		channelUsername        = "test_channel"
		channelTitle           = "Test Channel"
		firstMessageID         = 200
		firstMessageText       = "first message"
		lastMessageID          = 100
		lastMessageText        = "last message"
		nextRate               = 12345
	)

	channel := testutil.TestChannel(
		channelID,
		accessHash,
		channelUsername,
		channelTitle,
	)

	lastMessage := testutil.TestMessage(lastMessageID, 0, channelID, lastMessageText)

	raw := testutil.TestMessagesSlice(
		nextRate,
		channel,
		testutil.TestMessage(firstMessageID, 0, channelID, firstMessageText),
		lastMessage,
	)

	page, err := NewSearchPage(raw, testutil.TestLogger())
	if err != nil {
		t.Fatalf("NewPage() error = %v", err)
	}

	if page.Cursor == nil {
		t.Fatal("page.Cursor = nil, want cursor")
	}

	if got, want := page.Cursor.OffsetRate, nextRate; got != want {
		t.Errorf("OffsetRate = %d, want %d", got, want)
	}

	if got, want := page.Cursor.OffsetId, lastMessageID; got != want {
		t.Errorf("OffsetID = %d, want %d", got, want)
	}

	if page.Cursor.OffsetPeer == nil {
		t.Fatal("OffsetPeer = nil")
	}
}

func TestNewPageUnexpectedMessageListType(t *testing.T) {
	raw := &tg.MessagesChannelMessages{
		Messages: []tg.MessageClass{},
		Chats:    []tg.ChatClass{},
	}

	page, err := NewSearchPage(raw, testutil.TestLogger())

	if page != nil {
		t.Errorf("page = %v, want nil", page)
	}

	if err != etgerr.ErrUnexpectedMsgListType {
		t.Errorf("error = %v, want %v", err, etgerr.ErrUnexpectedMsgListType)
	}
}
