package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/chat/unit/discord_client_tester"
	"github.com/funtimecoding/soil/pkg/chat/unit/discord_server"
	"github.com/funtimecoding/soil/pkg/errors/classify"
	"testing"
)

func TestDiscordSearchMessagesFlattensHits(t *testing.T) {
	s := discord_server.New(t)
	s.AddMessage(5, 1, "alfa bravo")
	s.AddMessage(5, 2, "charlie")
	s.AddMessage(6, 3, "bravo delta")
	c := discord_client_tester.New(t).Client(s.URL)
	result := c.MustSearchMessages(t.Context(), 9, "bravo", 0)
	assert.Count(t, 2, result)
	assert.String(t, "alfa bravo", result[0].Content)
	assert.String(t, "bravo delta", result[1].Content)
}

func TestDiscordSearchUsersByPrefix(t *testing.T) {
	s := discord_server.New(t)
	s.AddMember(9, 1, "alfa")
	s.AddMember(9, 2, "bravo")
	c := discord_client_tester.New(t).Client(s.URL)
	result := c.MustSearchUsers(t.Context(), 9, "al", 0)
	assert.Count(t, 1, result)
	assert.String(t, "alfa", result[0].User.Username)
}

func TestDiscordMessageLookup(t *testing.T) {
	s := discord_server.New(t)
	s.AddMessage(5, 1, "alfa")
	c := discord_client_tester.New(t).Client(s.URL)
	assert.String(t, "alfa", c.MustMessage(t.Context(), 5, 1).Content)
	_, e := c.Message(t.Context(), 5, 9)
	assert.String(t, "not_found", classify.Class(e))
}
