package mock_client

import (
	"context"
	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/snowflake/v2"
	"github.com/funtimecoding/soil/pkg/errors"
)

func (c *Client) MustChannels(x context.Context, guild snowflake.ID) []discord.GuildChannel {
	result, e := c.Channels(x, guild)
	errors.Panic(e)

	return result
}
