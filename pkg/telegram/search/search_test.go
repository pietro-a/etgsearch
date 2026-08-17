package search

import (
	"context"
	"errors"
	"testing"

	"github.com/gotd/td/tg"
	"github.com/pietro-a/etgsearch/internal/etgerr"
	"github.com/pietro-a/etgsearch/internal/testutil"
)

type tgApiResponse struct {
	result tg.MessagesMessagesClass
	err    error
}

type testTelegramAPI struct {
	requests  []*tg.ChannelsSearchPostsRequest
	responses []tgApiResponse
	calls     int
}

func (tgApi *testTelegramAPI) ChannelsGetMessages(ctx context.Context, req *tg.ChannelsGetMessagesRequest) (tg.MessagesMessagesClass, error) {
	return nil, nil
}

func (tgApi *testTelegramAPI) ChannelsSearchPosts(ctx context.Context, req *tg.ChannelsSearchPostsRequest) (tg.MessagesMessagesClass, error) {
	reqCopy := *req
	tgApi.requests = append(tgApi.requests, &reqCopy)

	i := tgApi.calls
	tgApi.calls++

	if i >= len(tgApi.responses) {
		return nil, errors.New("unexpected API call")
	}

	return tgApi.responses[i].result, tgApi.responses[i].err
}

func TestSearchMultiplePages(t *testing.T) {
	const (
		channelID       int64 = 123456789
		accessHash      int64 = 987654321
		channelUsername       = "test_channel"
		channelTitle          = "Test Channel"
		nextRate              = 111
		message1ID            = 100
		message1Text          = "message 100"
		message2ID            = 90
		message2Text          = "message 90"
		message3ID            = 80
		message3Text          = "message 80"
	)

	channel := testutil.TestChannel(
		channelID,
		accessHash,
		channelUsername,
		channelTitle,
	)

	api := &testTelegramAPI{
		responses: []tgApiResponse{
			{
				result: testutil.TestMessagesSlice(
					nextRate,
					channel,
					testutil.TestMessage(message1ID, 0, channelID, message1Text),
					testutil.TestMessage(message2ID, 0, channelID, message2Text),
				),
			},
			{
				result: testutil.TestMessages(
					channel,
					testutil.TestMessage(message3ID, 0, channelID, message3Text),
				),
			},
		},
	}

	data := &SearchData{
		Hashtag: []string{"test_hashtag_1"},
	}

	messages, err := search(context.Background(), api, data, testutil.TestLogger())
	if err != nil {
		t.Fatalf("search() error = %v", err)
	}

	if got, want := len(messages), 3; got != want {
		t.Fatalf("len(messages) = %d, want %d", got, want)
	}

	gotIDs := make(map[int]bool)
	for _, m := range messages {
		gotIDs[m.ID] = true
	}

	for _, id := range []int{message1ID, message2ID, message3ID} {
		if !gotIDs[id] {
			t.Errorf("message ID %d not found", id)
		}
	}

	if got, want := len(api.requests), 2; got != want {
		t.Fatalf("number of API requests = %d, want %d", got, want)
	}

	first := api.requests[0]
	if got, want := first.GetOffsetID(), 0; got != want {
		t.Errorf("first request OffsetID = %d, want %d", got, want)
	}

	second := api.requests[1]

	if got, want := second.GetOffsetID(), message2ID; got != want {
		t.Errorf("second request OffsetID = %d, want %d", got, want)
	}

	if got, want := second.GetOffsetRate(), nextRate; got != want {
		t.Errorf("second request OffsetRate = %d, want %d", got, want)
	}

	peer, ok := second.GetOffsetPeer().(*tg.InputPeerChannel)
	if !ok {
		t.Fatalf(
			"second request OffsetPeer has type %T, want *tg.InputPeerChannel",
			second.GetOffsetPeer(),
		)
	}

	if got, want := peer.GetChannelID(), channelID; got != want {
		t.Errorf("second request ChannelID = %d, want %d", got, want)
	}

	if got, want := peer.GetAccessHash(), accessHash; got != want {
		t.Errorf("second request AccessHash = %d, want %d", got, want)
	}
}

func TestSearchMultipleHashtags(t *testing.T) {
	const (
		channel1ID       int64 = 1001
		accessHash1      int64 = 2001
		channel1Username       = "test_channel_1"
		channel1Title          = "Test Channel 1"
		channel2ID       int64 = 1002
		accessHash2      int64 = 2002
		channel2Username       = "test_channel_2"
		channel2Title          = "Test Channel 2"
		hashtag1               = "test_hashtag_1"
		hashtag2               = "test_hashtag_2"
		message1ID             = 101
		message1Text           = "message 101"
		message2ID             = 202
		message2Text           = "message 202"
	)

	channel1 := testutil.TestChannel(
		channel1ID,
		accessHash1,
		channel1Username,
		channel1Title,
	)

	channel2 := testutil.TestChannel(
		channel2ID,
		accessHash2,
		channel2Username,
		channel2Title,
	)

	api := &testTelegramAPI{
		responses: []tgApiResponse{
			{
				result: testutil.TestMessages(
					channel1,
					testutil.TestMessage(message1ID, 0, channel1ID, message1Text),
				),
			},
			{
				result: testutil.TestMessages(
					channel2,
					testutil.TestMessage(message2ID, 0, channel2ID, message2Text),
				),
			},
		},
	}

	data := &SearchData{
		Hashtag: []string{
			hashtag1,
			hashtag2,
		},
	}

	messages, err := search(context.Background(), api, data, testutil.TestLogger())
	if err != nil {
		t.Fatalf("search() error = %v", err)
	}

	if got, want := len(messages), 2; got != want {
		t.Fatalf("len(messages) = %d, want %d", got, want)
	}

	if got, want := messages[0].ID, 101; got != want {
		t.Errorf("messages[0].ID = %d, want %d", got, want)
	}

	if got, want := messages[1].ID, 202; got != want {
		t.Errorf("messages[1].ID = %d, want %d", got, want)
	}

	if got, want := len(api.requests), 2; got != want {
		t.Fatalf("number of API requests = %d, want %d", got, want)
	}

	got, ok := api.requests[0].GetHashtag()
	if !ok {
		t.Fatal("first request hashtag not set")
	}
	want := hashtag1
	if got != want {
		t.Errorf("first request hashtag = %q, want %q", got, want)
	}

	got, ok = api.requests[1].GetHashtag()
	if !ok {
		t.Fatal("second request hashtag not set")
	}
	want = hashtag2
	if got != want {
		t.Errorf("second request hashtag = %q, want %q", got, want)
	}
}

func TestSearchEmptyResult(t *testing.T) {
	const (
		hashtag = "test_hashtag"
	)

	api := &testTelegramAPI{
		responses: []tgApiResponse{
			{
				result: testutil.TestMessages(
					nil,
					nil,
				),
			},
		},
	}

	data := &SearchData{
		Hashtag: []string{hashtag},
	}

	messages, err := search(context.Background(), api, data, testutil.TestLogger())
	if err != nil {
		t.Fatalf("search() error = %v", err)
	}

	if got, want := len(messages), 0; got != want {
		t.Errorf("len(messages) = %d, want %d", got, want)
	}

	if got, want := len(api.requests), 1; got != want {
		t.Errorf("number of API requests = %d, want %d", got, want)
	}
}

func TestSearchAPIError(t *testing.T) {
	const (
		hashtag = "test_hashtag"
	)

	expectedErr := errors.New("test API error")

	api := &testTelegramAPI{
		responses: []tgApiResponse{
			{
				err: expectedErr,
			},
		},
	}

	data := &SearchData{
		Hashtag: []string{hashtag},
	}

	_, err := search(context.Background(), api, data, testutil.TestLogger())
	if !errors.Is(err, expectedErr) {
		t.Fatalf("search() error = %v, want %v", err, expectedErr)
	}
}

func TestSearchUnsupportedResponse(t *testing.T) {
	const (
		hashtag = "test_hashtag"
	)

	api := &testTelegramAPI{
		responses: []tgApiResponse{
			{
				result: nil,
			},
		},
	}

	data := &SearchData{
		Hashtag: []string{hashtag},
	}

	_, err := search(context.Background(), api, data, testutil.TestLogger())
	if !errors.Is(err, etgerr.ErrUnexpectedMsgListType) {
		t.Fatalf(
			"search() error = %v, want %v",
			err,
			etgerr.ErrUnexpectedMsgListType,
		)
	}
}

func TestSearchNoAccessHash(t *testing.T) {
	const (
		nextRate          = 123
		channelID   int64 = 123456789
		hashtag           = "test_hashtag"
		messageID         = 100
		messageText       = "test"
	)

	channel := &tg.Channel{
		ID: channelID,
	}

	api := &testTelegramAPI{
		responses: []tgApiResponse{
			{
				result: testutil.TestMessagesSlice(
					nextRate,
					channel,
					testutil.TestMessage(messageID, 0, channelID, messageText),
				),
			},
		},
	}

	data := &SearchData{
		Hashtag: []string{hashtag},
	}

	_, err := search(context.Background(), api, data, testutil.TestLogger())
	if !errors.Is(err, etgerr.ErrNoAccessHash) {
		t.Fatalf(
			"search() error = %v, want %v",
			err,
			etgerr.ErrNoAccessHash,
		)
	}
}

func TestSearchChannelInfo(t *testing.T) {
	const (
		channelID       int64 = 123456789
		accessHash      int64 = 987654321
		channelUsername       = "test_channel"
		channelTitle          = "Test Channel"
		hashtag               = "test_hashtag"
	)

	channel := testutil.TestChannel(
		channelID,
		accessHash,
		channelUsername,
		channelTitle,
	)

	api := &testTelegramAPI{
		responses: []tgApiResponse{
			{
				result: testutil.TestMessages(
					channel,
					testutil.TestMessage(100, 0, channelID, "test message"),
				),
			},
		},
	}

	data := &SearchData{
		Hashtag: []string{hashtag},
	}

	messages, err := search(context.Background(), api, data, testutil.TestLogger())
	if err != nil {
		t.Fatalf("search() error = %v", err)
	}

	if got, want := len(messages), 1; got != want {
		t.Fatalf("len(messages) = %d, want %d", got, want)
	}

	if messages[0].Channel == nil {
		t.Fatal("messages[0].Channel = nil, want channel")
	}

	if got, want := messages[0].ChannelID, channelID; got != want {
		t.Errorf(
			"messages[0].Channel.ID = %d, want %d",
			got,
			want,
		)
	}

	if got, want := messages[0].Channel.Username, channelUsername; *got != want {
		t.Errorf(
			"messages[0].Channel.Username = %v, want %v",
			got,
			want,
		)
	}

	if got, want := messages[0].Channel.Title, channelTitle; got == nil || *got != want {
		t.Errorf(
			"messages[0].Channel.Title = %v, want %q",
			got,
			want,
		)
	}
}
