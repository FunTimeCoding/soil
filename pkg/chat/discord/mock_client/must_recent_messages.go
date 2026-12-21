package mock_client

import (
	"context"
	"github.com/disgoorg/snowflake/v2"
	"github.com/funtimecoding/soil/pkg/chat/discord/message"
	"github.com/funtimecoding/soil/pkg/errors"
)

func (c *Client) MustRecentMessages(
	x context.Context,
	channel snowflake.ID,
	limit int,
) []*message.Message {
	result, e := c.RecentMessages(x, channel, limit)
	errors.Panic(e)

	return result
}
