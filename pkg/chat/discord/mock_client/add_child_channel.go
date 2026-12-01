package mock_client

import (
	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/snowflake/v2"
)

func (c *Client) AddChildChannel(
	guild snowflake.ID,
	category snowflake.ID,
	identifier snowflake.ID,
	name string,
	kind discord.ChannelType,
) {
	c.store(
		&channelPayload{
			Identifier: identifier,
			Guild:      guild,
			Name:       name,
			Type:       kind,
			Parent:     new(category),
		},
	)
}
