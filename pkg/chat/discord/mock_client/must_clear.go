package mock_client

import (
	"github.com/disgoorg/snowflake/v2"
	"github.com/funtimecoding/soil/pkg/errors"
)

func (c *Client) MustClear(channel snowflake.ID) int {
	result, e := c.Clear(channel)
	errors.PanicOnError(e)

	return result
}
