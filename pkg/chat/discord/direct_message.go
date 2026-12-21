package discord

import (
	"context"
	"github.com/disgoorg/disgo/rest"
	"github.com/disgoorg/snowflake/v2"
	"github.com/funtimecoding/soil/pkg/chat/discord/message"
)

func (c *Client) DirectMessage(
	x context.Context,
	user snowflake.ID,
	text string,
) (*message.Message, error) {
	channel, e := c.client.CreateDMChannel(user, rest.WithCtx(x))

	if e != nil {
		return nil, wrapError(e)
	}

	return c.PostSimple(x, channel.ID(), text)
}
