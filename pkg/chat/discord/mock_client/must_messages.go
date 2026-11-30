package mock_client

import (
	"github.com/disgoorg/snowflake/v2"
	"github.com/funtimecoding/soil/pkg/chat/discord/message"
	"github.com/funtimecoding/soil/pkg/errors"
	"time"
)

func (c *Client) MustMessages(
	channel snowflake.ID,
	since time.Time,
) []*message.Message {
	result, e := c.Messages(channel, since)
	errors.PanicOnError(e)

	return result
}
