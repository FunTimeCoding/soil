package mock_client

import (
	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/snowflake/v2"
)

func New(
	identifier snowflake.ID,
	username string,
) *Client {
	result := &Client{
		me:       &discord.OAuth2User{ID: identifier, Username: username},
		channels: map[snowflake.ID][]discord.GuildChannel{},
		messages: map[snowflake.ID][]discord.Message{},
		members:  map[snowflake.ID][]discord.Member{},
	}

	return result
}
