package mock_client

import (
	"github.com/disgoorg/snowflake/v2"
	"github.com/funtimecoding/soil/pkg/errors"
)

func (c *Client) MustDeleteMessage(
	channel snowflake.ID,
	message snowflake.ID,
) {
	errors.PanicOnError(c.DeleteMessage(channel, message))
}
