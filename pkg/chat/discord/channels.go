package discord

import (
	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/disgo/rest"
	"github.com/disgoorg/snowflake/v2"
)

func (c *Client) Channels(guild snowflake.ID) ([]discord.GuildChannel, error) {
	result, e := c.client.GetGuildChannels(guild, rest.WithCtx(c.context))

	return result, wrapError(e)
}
