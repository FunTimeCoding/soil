package mock_client

import (
	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/snowflake/v2"
	"testing"
)

func New(
	t *testing.T,
	identifier snowflake.ID,
	username string,
) *Client {
	t.Helper()
	result := &Client{
		me: &discord.OAuth2User{
			User: discord.User{ID: identifier, Username: username},
		},
		channels: map[snowflake.ID][]discord.GuildChannel{},
		messages: map[snowflake.ID][]discord.Message{},
		members:  map[snowflake.ID][]discord.Member{},
	}
	t.Cleanup(result.Close)

	return result
}
