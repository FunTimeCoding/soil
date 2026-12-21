package mock_client

import (
	"context"
	"github.com/disgoorg/snowflake/v2"
	"github.com/funtimecoding/soil/pkg/errors"
)

func (c *Client) MustClear(x context.Context, channel snowflake.ID) int {
	result, e := c.Clear(x, channel)
	errors.Panic(e)

	return result
}
