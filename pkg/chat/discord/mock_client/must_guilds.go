package mock_client

import (
	"github.com/disgoorg/disgo/discord"
	"github.com/funtimecoding/soil/pkg/errors"
)

func (c *Client) MustGuilds() []discord.OAuth2Guild {
	result, e := c.Guilds()
	errors.PanicOnError(e)

	return result
}
