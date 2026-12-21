package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/chat/discord/message"
	"github.com/funtimecoding/soil/pkg/errors"
)

func (c *Client) MustReply(
	x context.Context,
	m *message.Message,
	text string,
) *message.Message {
	result, e := c.Reply(x, m, text)
	errors.Panic(e)

	return result
}
