package mock_client

import (
	"context"
	"github.com/disgoorg/snowflake/v2"
	"github.com/funtimecoding/soil/pkg/chat/discord/message"
	"github.com/funtimecoding/soil/pkg/errors"
	"time"
)

func (c *Client) MustMessages(
	x context.Context,
	channel snowflake.ID,
	since time.Time,
) []*message.Message {
	result, e := c.Messages(x, channel, since)
	errors.Panic(e)

	return result
}
