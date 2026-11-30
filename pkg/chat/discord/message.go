package discord

import (
	"github.com/disgoorg/disgo/rest"
	"github.com/disgoorg/snowflake/v2"
	"github.com/funtimecoding/soil/pkg/chat/discord/message"
)

func (c *Client) Message(
	channel snowflake.ID,
	identifier snowflake.ID,
) (*message.Message, error) {
	result, e := c.client.GetMessage(
		channel,
		identifier,
		rest.WithCtx(c.context),
	)

	if e != nil {
		return nil, wrapError(e)
	}

	return message.New(result), nil
}
