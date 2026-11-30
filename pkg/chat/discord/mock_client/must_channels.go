package mock_client

import (
	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/snowflake/v2"
	"github.com/funtimecoding/soil/pkg/errors"
)

func (c *Client) MustChannels(guild snowflake.ID) []discord.GuildChannel {
	result, e := c.Channels(guild)
	errors.PanicOnError(e)

	return result
}
