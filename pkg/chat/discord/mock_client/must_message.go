package mock_client

import (
	"context"
	"github.com/disgoorg/snowflake/v2"
	"github.com/funtimecoding/soil/pkg/chat/discord/message"
	"github.com/funtimecoding/soil/pkg/errors"
)

func (c *Client) MustMessage(
	x context.Context,
	channel snowflake.ID,
	identifier snowflake.ID,
) *message.Message {
	result, e := c.Message(x, channel, identifier)
	errors.Panic(e)

	return result
}
