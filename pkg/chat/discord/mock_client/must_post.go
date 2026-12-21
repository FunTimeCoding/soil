package mock_client

import (
	"context"
	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/snowflake/v2"
	"github.com/funtimecoding/soil/pkg/chat/discord/message"
	"github.com/funtimecoding/soil/pkg/errors"
)

func (c *Client) MustPost(
	x context.Context,
	channel snowflake.ID,
	create discord.MessageCreate,
) *message.Message {
	result, e := c.Post(x, channel, create)
	errors.Panic(e)

	return result
}
