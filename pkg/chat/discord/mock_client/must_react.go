package mock_client

import (
	"github.com/funtimecoding/soil/pkg/chat/discord/message"
	"github.com/funtimecoding/soil/pkg/errors"
)

func (c *Client) MustReact(
	m *message.Message,
	emoji string,
) {
	errors.PanicOnError(c.React(m, emoji))
}
