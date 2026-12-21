package discord

import (
	"context"
	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/disgo/rest"
	"github.com/disgoorg/snowflake/v2"
	"github.com/funtimecoding/soil/pkg/chat/discord/message"
)

func (c *Client) Post(
	x context.Context,
	channel snowflake.ID,
	create discord.MessageCreate,
) (*message.Message, error) {
	result, e := c.client.CreateMessage(channel, create, rest.WithCtx(x))

	if e != nil {
		return nil, wrapError(e)
	}

	return message.New(result), nil
}
