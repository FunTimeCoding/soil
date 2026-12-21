package mock_client

import (
	"context"
	"github.com/disgoorg/disgo/discord"
	"github.com/funtimecoding/soil/pkg/chat/discord/message"
)

func (c *Client) Reply(
	x context.Context,
	m *message.Message,
	text string,
) (*message.Message, error) {
	return c.Post(
		x,
		m.Channel,
		discord.MessageCreate{
			Content: text,
			MessageReference: &discord.MessageReference{
				MessageID: new(m.Identifier),
				ChannelID: new(m.Channel),
			},
		},
	)
}
