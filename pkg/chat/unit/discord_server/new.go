package discord_server

import (
	"github.com/disgoorg/snowflake/v2"
	"net/http"
	"net/http/httptest"
	"testing"
)

func New(
	t *testing.T,
	o ...Option,
) *Server {
	t.Helper()
	result := &Server{
		t:        t,
		sequence: 1000,
		messages: map[snowflake.ID][]*messagePayload{},
		members:  map[snowflake.ID][]*memberPayload{},
	}

	for _, f := range o {
		f(result)
	}

	m := http.NewServeMux()
	m.HandleFunc("GET /api/v10/users/@me/guilds", result.guildPage)
	m.HandleFunc("POST /api/v10/users/@me/channels", result.openDirect)
	m.HandleFunc("GET /api/v10/channels/{channel}/messages", result.messagePage)
	m.HandleFunc(
		"POST /api/v10/channels/{channel}/messages",
		result.createMessage,
	)
	m.HandleFunc(
		"GET /api/v10/channels/{channel}/messages/{message}",
		result.getMessage,
	)
	m.HandleFunc(
		"DELETE /api/v10/channels/{channel}/messages/{message}",
		result.deleteMessage,
	)
	m.HandleFunc(
		"GET /api/v10/guilds/{guild}/messages/search",
		result.searchMessages,
	)
	m.HandleFunc(
		"GET /api/v10/guilds/{guild}/members/search",
		result.searchMembers,
	)
	m.HandleFunc(
		"PUT /api/v10/channels/{channel}/messages/{message}/reactions/{emoji}/@me",
		result.addReaction,
	)

	if result.asked != nil {
		m.HandleFunc("GET /api/v10/users/@me", result.heldSelf)
	}

	result.Server = httptest.NewServer(m)
	t.Cleanup(result.Close)

	return result
}
