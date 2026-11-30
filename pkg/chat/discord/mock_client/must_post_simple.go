package mock_client

import (
	"github.com/disgoorg/snowflake/v2"
	"github.com/funtimecoding/soil/pkg/chat/discord/message"
	"github.com/funtimecoding/soil/pkg/errors"
)

func (c *Client) MustPostSimple(
	channel snowflake.ID,
	text string,
) *message.Message {
	result, e := c.PostSimple(channel, text)
	errors.PanicOnError(e)

	return result
}
