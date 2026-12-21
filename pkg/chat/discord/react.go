package discord

import (
	"context"
	"github.com/disgoorg/disgo/rest"
	"github.com/funtimecoding/soil/pkg/chat/discord/message"
)

func (c *Client) React(
	x context.Context,
	m *message.Message,
	emoji string,
) error {
	return wrapError(
		c.client.AddReaction(m.Channel, m.Identifier, emoji, rest.WithCtx(x)),
	)
}
