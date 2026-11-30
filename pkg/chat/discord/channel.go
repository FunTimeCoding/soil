package discord

import (
	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/disgo/rest"
	"github.com/disgoorg/snowflake/v2"
)

func (c *Client) Channel(identifier snowflake.ID) (discord.Channel, error) {
	result, e := c.client.GetChannel(identifier, rest.WithCtx(c.context))

	return result, wrapError(e)
}
