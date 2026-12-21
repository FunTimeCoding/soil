package mock_client

import (
	"context"
	"github.com/disgoorg/snowflake/v2"
	"github.com/funtimecoding/soil/pkg/chat/discord/message"
)

func (c *Client) DirectMessage(
	x context.Context,
	user snowflake.ID,
	text string,
) (*message.Message, error) {
	return c.PostSimple(x, user, text)
}
