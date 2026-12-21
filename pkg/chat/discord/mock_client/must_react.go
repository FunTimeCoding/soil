package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/chat/discord/message"
	"github.com/funtimecoding/soil/pkg/errors"
)

func (c *Client) MustReact(
	x context.Context,
	m *message.Message,
	emoji string,
) {
	errors.Panic(c.React(x, m, emoji))
}
