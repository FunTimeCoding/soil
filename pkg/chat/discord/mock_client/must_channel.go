package mock_client

import (
	"context"
	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/snowflake/v2"
	"github.com/funtimecoding/soil/pkg/errors"
)

func (c *Client) MustChannel(x context.Context, identifier snowflake.ID) discord.Channel {
	result, e := c.Channel(x, identifier)
	errors.Panic(e)

	return result
}
