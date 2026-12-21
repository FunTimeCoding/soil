package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/godiscordd/constant"
	"github.com/funtimecoding/soil/pkg/tool/godiscordd/unit/service_tester"
	"testing"
)

func TestMalformedIdentifierFailsQuietly(t *testing.T) {
	o := service_tester.New(t)
	assert.StringContains(
		t,
		`channel_id is not a Discord identifier: "alfa"`,
		o.Tools().MustCallToolError(
			constant.GetChannel,
			map[string]any{"channel_id": "alfa"},
		),
	)
	assert.Count(t, 0, o.Reporter.Events())
}

func TestPostMessageOverModelContext(t *testing.T) {
	o := service_tester.New(t)
	assert.StringContains(
		t,
		`"content": "hello"`,
		o.Tools().MustCallTool(
			constant.PostMessage,
			map[string]any{"channel_id": "5", "message": "hello"},
		),
	)
	assert.Count(t, 1, o.Discord.MustRecentMessages(t.Context(), 5, 10))
}

func TestReplyToMissingMessageAnsweredQuietly(t *testing.T) {
	o := service_tester.New(t)
	assert.StringContains(
		t,
		"message not found: 9",
		o.Tools().MustCallToolError(
			constant.ReplyToMessage,
			map[string]any{
				"channel_id": "5",
				"message_id": "9",
				"message":    "again",
			},
		),
	)
	assert.Count(t, 0, o.Reporter.Events())
}

func TestTruncatedHistoryCarriesNote(t *testing.T) {
	o := service_tester.New(t)
	o.Discord.AddMessage(5, 1, "first")
	o.Discord.AddMessage(5, 2, "second")
	assert.StringContains(
		t,
		"showing the newest 1 of 2 messages",
		o.Tools().MustCallTool(
			constant.GetChannelHistory,
			map[string]any{
				"channel_id": "5",
				"since":      "2015-01-01T00:00:00Z",
				"limit":      1,
			},
		),
	)
}
