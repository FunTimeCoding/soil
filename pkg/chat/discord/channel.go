package discord

import (
	"context"
	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/disgo/rest"
	"github.com/disgoorg/snowflake/v2"
)

func (c *Client) Channel(x context.Context, identifier snowflake.ID) (discord.Channel, error) {
	result, e := c.client.GetChannel(identifier, rest.WithCtx(x))

	return result, wrapError(e)
}
