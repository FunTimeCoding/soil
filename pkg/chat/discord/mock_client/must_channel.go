package mock_client

import (
	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/snowflake/v2"
	"github.com/funtimecoding/soil/pkg/errors"
)

func (c *Client) MustChannel(identifier snowflake.ID) discord.Channel {
	result, e := c.Channel(identifier)
	errors.PanicOnError(e)

	return result
}
