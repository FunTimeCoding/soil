package mock_client

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/chat/discord/message"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
)

func (c *Client) React(
	x context.Context,
	m *message.Message,
	emoji string,
) error {
	if c.Failure != nil {
		return c.Failure
	}

	for _, stored := range c.messages[m.Channel] {
		if stored.ID == m.Identifier {
			c.Reacted = append(
				c.Reacted,
				fmt.Sprintf("%s %s", m.Identifier, emoji),
			)

			return nil
		}
	}

	return not_found.New("message", m.Identifier)
}
