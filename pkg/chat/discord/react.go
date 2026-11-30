package discord

import (
	"github.com/disgoorg/disgo/rest"
	"github.com/funtimecoding/soil/pkg/chat/discord/message"
)

func (c *Client) React(
	m *message.Message,
	emoji string,
) error {
	return wrapError(
		c.client.AddReaction(
			m.Channel,
			m.Identifier,
			emoji,
			rest.WithCtx(c.context),
		),
	)
}
