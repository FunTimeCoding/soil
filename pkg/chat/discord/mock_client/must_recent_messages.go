package mock_client

import (
	"github.com/disgoorg/snowflake/v2"
	"github.com/funtimecoding/soil/pkg/chat/discord/message"
	"github.com/funtimecoding/soil/pkg/errors"
)

func (c *Client) MustRecentMessages(
	channel snowflake.ID,
	limit int,
) []*message.Message {
	result, e := c.RecentMessages(channel, limit)
	errors.PanicOnError(e)

	return result
}
