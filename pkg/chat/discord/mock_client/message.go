package mock_client

import (
	"context"
	"github.com/disgoorg/snowflake/v2"
	"github.com/funtimecoding/soil/pkg/chat/discord/message"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
)

func (c *Client) Message(
	x context.Context,
	channel snowflake.ID,
	identifier snowflake.ID,
) (*message.Message, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	for _, m := range c.messages[channel] {
		if m.ID == identifier {
			return message.New(&m), nil
		}
	}

	return nil, not_found.New("message", identifier)
}
