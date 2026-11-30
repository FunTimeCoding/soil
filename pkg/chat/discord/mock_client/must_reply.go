package mock_client

import (
	"github.com/funtimecoding/soil/pkg/chat/discord/message"
	"github.com/funtimecoding/soil/pkg/errors"
)

func (c *Client) MustReply(
	m *message.Message,
	text string,
) *message.Message {
	result, e := c.Reply(m, text)
	errors.PanicOnError(e)

	return result
}
