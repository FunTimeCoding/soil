package mock_client

import (
	"context"
	"github.com/disgoorg/snowflake/v2"
	"github.com/funtimecoding/soil/pkg/chat/discord/message"
	"github.com/funtimecoding/soil/pkg/errors"
)

func (c *Client) MustDirectMessage(
	x context.Context,
	user snowflake.ID,
	text string,
) *message.Message {
	result, e := c.DirectMessage(x, user, text)
	errors.Panic(e)

	return result
}
