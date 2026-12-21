package mock_client

import (
	"context"
	"github.com/disgoorg/snowflake/v2"
	"github.com/funtimecoding/soil/pkg/errors"
)

func (c *Client) MustDeleteMessage(
	x context.Context,
	channel snowflake.ID,
	message snowflake.ID,
) {
	errors.Panic(c.DeleteMessage(x, channel, message))
}
