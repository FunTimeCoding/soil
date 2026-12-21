package mock_client

import (
	"context"
	"github.com/disgoorg/snowflake/v2"
	"github.com/funtimecoding/soil/pkg/chat/discord/message"
	"slices"
)

func (c *Client) RecentMessages(
	x context.Context,
	channel snowflake.ID,
	limit int,
) ([]*message.Message, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	stored := c.messages[channel]

	return message.NewSlice(
		slices.Clone(stored[max(0, len(stored)-limit):]),
	), nil
}
