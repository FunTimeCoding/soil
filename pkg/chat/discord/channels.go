package discord

import (
	"context"
	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/disgo/rest"
	"github.com/disgoorg/snowflake/v2"
)

func (c *Client) Channels(x context.Context, guild snowflake.ID) ([]discord.GuildChannel, error) {
	result, e := c.client.GetGuildChannels(guild, rest.WithCtx(x))

	return result, wrapError(e)
}
