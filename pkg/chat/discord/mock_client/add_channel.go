package mock_client

import (
	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/snowflake/v2"
	"github.com/funtimecoding/soil/pkg/notation"
)

func (c *Client) AddChannel(
	guild snowflake.ID,
	identifier snowflake.ID,
	name string,
) {
	var u discord.UnmarshalChannel
	notation.MustDecodeBytes(
		notation.Marshal(
			&channelPayload{
				Identifier: identifier,
				Guild:      guild,
				Name:       name,
				Type:       discord.ChannelTypeGuildText,
			},
		),
		&u,
		false,
	)
	c.channels[guild] = append(
		c.channels[guild],
		u.Channel.(discord.GuildChannel),
	)
}
