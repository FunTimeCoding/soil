package mock_client

import (
	"context"
	"github.com/disgoorg/snowflake/v2"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"slices"
)

func (c *Client) DeleteMessage(
	x context.Context,
	channel snowflake.ID,
	message snowflake.ID,
) error {
	if c.Failure != nil {
		return c.Failure
	}

	messages := c.messages[channel]

	for i, m := range messages {
		if m.ID == message {
			c.messages[channel] = slices.Delete(messages, i, i+1)
			c.Deleted = append(c.Deleted, message)

			return nil
		}
	}

	return not_found.New("message", message)
}
