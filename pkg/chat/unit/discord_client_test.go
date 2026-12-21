package unit

import (
	"context"
	"github.com/disgoorg/snowflake/v2"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/chat/discord/mock_client"
	"github.com/funtimecoding/soil/pkg/chat/face"
	"github.com/funtimecoding/soil/pkg/chat/unit/discord_client_tester"
	"github.com/funtimecoding/soil/pkg/chat/unit/discord_server"
	"github.com/funtimecoding/soil/pkg/errors/classify"
	"github.com/funtimecoding/soil/pkg/web/upstream_server"
	"net/http"
	"testing"
)

func TestDiscordMe(t *testing.T) {
	s := upstream_server.New(
		t,
		upstream_server.WithObject(),
		upstream_server.WithAnswer(`{"id":"7","username":"bravo"}`),
	)
	c := discord_client_tester.New(t).Client(s.URL)
	assert.String(t, "bravo", c.MustMe(t.Context()).Username)
	assert.String(t, "/api/v10/users/@me", s.Last().URL.Path)
	assert.String(t, "Bot test-token", s.Last().Header.Get("Authorization"))
	assert.Prefix(t, "DiscordBot (", s.Last().Header.Get("User-Agent"))
}

func TestDiscordMissingChannelNotFound(t *testing.T) {
	s := upstream_server.New(
		t,
		upstream_server.WithObject(),
		upstream_server.WithStatus(http.StatusNotFound),
		upstream_server.WithAnswer(`{"message":"Unknown Channel","code":10003}`),
	)
	_, e := discord_client_tester.New(t).Client(s.URL).Channel(t.Context(), 1)
	assert.String(t, "not_found", classify.Class(e))
	assert.String(t, "10003: Unknown Channel", e.Error())
}

func TestDiscordUnauthorizedCaptured(t *testing.T) {
	s := upstream_server.New(
		t,
		upstream_server.WithObject(),
		upstream_server.WithStatus(http.StatusUnauthorized),
		upstream_server.WithAnswer(`{"message":"401: Unauthorized","code":0}`),
	)
	e := discord_client_tester.New(t).Client(s.URL).Reachable(t.Context())
	assert.String(t, "", classify.Class(e))
	assert.True(t, classify.Reportable(e))
}

func TestDiscordStoppedUpstreamUnreachable(t *testing.T) {
	s := upstream_server.New(t)
	c := discord_client_tester.New(t).Client(s.URL)
	s.Close()
	e := c.Reachable(context.Background())
	assert.String(t, "unreachable", classify.Class(e))
}

func TestDiscordGuildsPaging(t *testing.T) {
	s := discord_server.New(t)

	for i := range 201 {
		s.AddGuild(snowflake.ID(i+1), "guild")
	}

	c := discord_client_tester.New(t).Client(s.URL)
	assert.Count(t, 201, c.MustGuilds(t.Context()))
	assert.Any(t, []string{"", "200"}, s.Afters())
}

func TestDiscordClearDeletesEveryMessage(t *testing.T) {
	s := discord_server.New(t)
	s.AddMessage(5, 1, "first")
	s.AddMessage(5, 2, "second")
	s.AddMessage(5, 3, "third")
	s.AddMessage(6, 4, "elsewhere")
	c := discord_client_tester.New(t).Client(s.URL)
	assert.Integer(t, 3, c.MustClear(t.Context(), 5))
	assert.Any(t, []snowflake.ID{3, 2, 1}, s.Deleted())
	assert.Integer(t, 0, c.MustClear(t.Context(), 5))
}

func TestDiscordMissingMessageNotFound(t *testing.T) {
	s := discord_server.New(t)
	e := discord_client_tester.New(t).Client(s.URL).DeleteMessage(
		t.Context(),
		5,
		9,
	)
	assert.String(t, "not_found", classify.Class(e))
}

func TestDiscordClientAndItsMockShareFace(t *testing.T) {
	s := upstream_server.New(t)
	faces := []face.DiscordClient{
		discord_client_tester.New(t).Client(s.URL),
		mock_client.New(7, "bravo"),
	}
	assert.Count(t, 2, faces)
}

func TestDiscordMockClearDeletesEveryMessage(t *testing.T) {
	c := mock_client.New(7, "bravo")
	c.AddMessage(5, 1, "first")
	c.AddMessage(5, 2, "second")
	assert.Integer(t, 2, c.MustClear(t.Context(), 5))
	assert.Any(t, []snowflake.ID{1, 2}, c.Deleted)
}

func TestDiscordMockChannelLookup(t *testing.T) {
	c := mock_client.New(7, "bravo")
	c.AddChannel(3, 4, "general")
	assert.String(t, "general", c.MustChannel(t.Context(), 4).Name())
	_, e := c.Channel(t.Context(), 9)
	assert.String(t, "not_found", classify.Class(e))
}
