package mock_client

import (
	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/snowflake/v2"
)

func (c *Client) AddCategory(
	guild snowflake.ID,
	identifier snowflake.ID,
	name string,
) {
	c.store(
		&channelPayload{
			Identifier: identifier,
			Guild:      guild,
			Name:       name,
			Type:       discord.ChannelTypeGuildCategory,
		},
	)
}
