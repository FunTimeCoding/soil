package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/notation"
	"github.com/funtimecoding/soil/pkg/tool/gomattermostd/model_context/response"
	"testing"
)

func TestHistoryPostKeys(t *testing.T) {
	assert.String(
		t,
		`{"id":"alfa","username":"","message":"bravo","create_time":"2026-01-02 03:04"}`,
		string(
			notation.Marshal(
				response.NewHistoryPost("alfa", "bravo", "2026-01-02 03:04"),
			),
		),
	)
}

func TestMessageMatchKeys(t *testing.T) {
	assert.String(
		t,
		`{"identifier":"alfa","channel":"","username":"","message":"bravo","create_time":"2026-01-02 03:04"}`,
		string(
			notation.Marshal(
				response.NewMessageMatch("alfa", "bravo", "2026-01-02 03:04"),
			),
		),
	)
}

func TestReplyKeys(t *testing.T) {
	assert.String(
		t,
		`{"id":"alfa","username":"","message":"bravo","create_time":"2026-01-02 03:04"}`,
		string(
			notation.Marshal(
				response.NewReply("alfa", "bravo", "2026-01-02 03:04"),
			),
		),
	)
}

func TestChannelMatchKeys(t *testing.T) {
	v := response.NewChannelMatch("alfa", "bravo", "Charlie", "O")
	v.LastPostTime = "2026-01-02 03:04"
	assert.String(
		t,
		`{"identifier":"alfa","name":"bravo","display_name":"Charlie","type":"O","last_post_time":"2026-01-02 03:04"}`,
		string(notation.Marshal(v)),
	)
}

func TestJoinedChannelKeys(t *testing.T) {
	assert.String(
		t,
		`{"identifier":"alfa","name":"bravo","display_name":"Charlie","type":"O","last_post_time":"2026-01-02 03:04"}`,
		string(
			notation.Marshal(
				response.NewJoinedChannel(
					"alfa",
					"bravo",
					"Charlie",
					"O",
					"2026-01-02 03:04",
				),
			),
		),
	)
}

func TestThreadKeys(t *testing.T) {
	assert.String(
		t,
		`{"post_identifier":"alfa","author":"","message":"","reply_count":2,"unread_replies":1,"unread_mentions":0,"last_reply_time":"2026-01-02 03:04"}`,
		string(
			notation.Marshal(
				response.NewThread("alfa", 2, 1, 0, "2026-01-02 03:04"),
			),
		),
	)
}

func TestSubscriptionKeys(t *testing.T) {
	assert.String(
		t,
		`{"root":"alfa","label":"bravo","channel":"charlie","last_event_time":"2026-01-02 03:04"}`,
		string(
			notation.Marshal(
				response.NewSubscription(
					"alfa",
					"bravo",
					"charlie",
					"2026-01-02 03:04",
				),
			),
		),
	)
}
