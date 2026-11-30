package mock_client

import (
	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/snowflake/v2"
)

func (c *Client) AddGuild(
	identifier snowflake.ID,
	name string,
) {
	c.guilds = append(c.guilds, discord.OAuth2Guild{ID: identifier, Name: name})
}
