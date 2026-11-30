package mock_client

import (
	"github.com/disgoorg/snowflake/v2"
	"github.com/funtimecoding/soil/pkg/chat/discord/message"
	"github.com/funtimecoding/soil/pkg/errors"
)

func (c *Client) MustMessage(
	channel snowflake.ID,
	identifier snowflake.ID,
) *message.Message {
	result, e := c.Message(channel, identifier)
	errors.PanicOnError(e)

	return result
}
