package mock_client

import (
	"context"
	"github.com/disgoorg/disgo/discord"
	"github.com/funtimecoding/soil/pkg/errors"
)

func (c *Client) MustGuilds(x context.Context) []discord.OAuth2Guild {
	result, e := c.Guilds(x)
	errors.Panic(e)

	return result
}
