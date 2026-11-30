package mock_client

import (
	"github.com/disgoorg/snowflake/v2"
	"github.com/funtimecoding/soil/pkg/chat/discord/message"
	"github.com/funtimecoding/soil/pkg/errors"
)

func (c *Client) MustDirectMessage(
	user snowflake.ID,
	text string,
) *message.Message {
	result, e := c.DirectMessage(user, text)
	errors.PanicOnError(e)

	return result
}
