package unit

import (
	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/snowflake/v2"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/chat/discord/message"
	"github.com/funtimecoding/soil/pkg/chat/discord/mock_client"
	"github.com/funtimecoding/soil/pkg/chat/unit/discord_client_tester"
	"github.com/funtimecoding/soil/pkg/chat/unit/discord_server"
	"github.com/funtimecoding/soil/pkg/errors/classify"
	"testing"
	"time"
)

func TestDiscordRecentMessagesOldestFirst(t *testing.T) {
	s := discord_server.New(t)
	s.AddMessage(5, 1, "first")
	s.AddMessage(5, 2, "second")
	s.AddMessage(5, 3, "third")
	c := discord_client_tester.New(t).Client(s.URL)
	result := c.MustRecentMessages(t.Context(), 5, 2)
	assert.Count(t, 2, result)
	assert.String(t, "second", result[0].Content)
	assert.String(t, "third", result[1].Content)
}

func TestDiscordMessagesSinceWalksPages(t *testing.T) {
	s := discord_server.New(t)
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

	for i := range 250 {
		s.AddMessage(
			5,
			snowflake.New(start.Add(time.Duration(i)*time.Minute)),
			"m",
		)
	}

	c := discord_client_tester.New(t).Client(s.URL)
	result := c.MustMessages(t.Context(), 5, start.Add(10*time.Minute))
	assert.Count(t, 240, result)
	assert.Any(
		t,
		snowflake.New(start.Add(10*time.Minute)),
		result[0].Identifier,
	)
	assert.Any(
		t,
		snowflake.New(start.Add(249*time.Minute)),
		result[239].Identifier,
	)
}

func TestDiscordMessagesZeroSinceReadsFromOldest(t *testing.T) {
	s := discord_server.New(t)

	for i := range 150 {
		s.AddMessage(5, snowflake.ID(i+1000), "m")
	}

	c := discord_client_tester.New(t).Client(s.URL)
	assert.Count(t, 150, c.MustMessages(t.Context(), 5, time.Time{}))
}

func TestDiscordPostAllowsUserMentionsOnly(t *testing.T) {
	s := discord_server.New(t)
	c := discord_client_tester.New(t).Client(s.URL)
	m := c.MustPostSimple(t.Context(), 5, "hello")
	assert.String(t, "hello", m.Content)
	assert.Any(t, snowflake.ID(5), m.Channel)
	assert.StringContains(t, `"parse":["users"]`, s.Created()[0])
	assert.StringNotContains(t, "everyone", s.Created()[0])
}

func TestDiscordReplyReferencesMessage(t *testing.T) {
	s := discord_server.New(t)
	c := discord_client_tester.New(t).Client(s.URL)
	c.MustReply(t.Context(), c.MustPostSimple(t.Context(), 5, "hello"), "again")
	assert.StringContains(t, `"message_id":"1001"`, s.Created()[1])
}

func TestDiscordReactEncodesEmoji(t *testing.T) {
	s := discord_server.New(t)
	c := discord_client_tester.New(t).Client(s.URL)
	c.MustReact(t.Context(), c.MustPostSimple(t.Context(), 5, "hello"), "👍")
	assert.Any(
		t,
		[]string{"/api/v10/channels/5/messages/1001/reactions/%F0%9F%91%8D/@me"},
		s.Reactions(),
	)
}

func TestDiscordDirectMessageOpensChannel(t *testing.T) {
	s := discord_server.New(t)
	c := discord_client_tester.New(t).Client(s.URL)
	assert.Any(
		t,
		snowflake.ID(43),
		c.MustDirectMessage(t.Context(), 42, "hi").Channel,
	)
}

func TestDiscordMockReplyReferencesMessage(t *testing.T) {
	c := mock_client.New(7, "bravo")
	m := c.MustPostSimple(t.Context(), 5, "hello")
	r := c.MustReply(t.Context(), m, "again")
	assert.Any(t, m.Identifier, *r.Raw.MessageReference.MessageID)
	assert.Count(t, 2, c.MustRecentMessages(t.Context(), 5, 10))
}

func TestDiscordMockReactMissingMessageNotFound(t *testing.T) {
	c := mock_client.New(7, "bravo")
	c.MustReact(t.Context(), c.MustPostSimple(t.Context(), 6, "x"), "👍")
	assert.Count(t, 1, c.Reacted)
	e := c.React(
		t.Context(),
		message.New(&discord.Message{ID: 99, ChannelID: 6}),
		"👍",
	)
	assert.String(t, "not_found", classify.Class(e))
}
