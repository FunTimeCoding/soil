package mock_client

import (
	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/snowflake/v2"
	"github.com/funtimecoding/soil/pkg/chat/discord/message"
	"github.com/funtimecoding/soil/pkg/errors"
)

func (c *Client) MustPost(
	channel snowflake.ID,
	create discord.MessageCreate,
) *message.Message {
	result, e := c.Post(channel, create)
	errors.PanicOnError(e)

	return result
}
