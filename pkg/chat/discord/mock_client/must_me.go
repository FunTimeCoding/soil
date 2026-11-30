package mock_client

import (
	"github.com/disgoorg/disgo/discord"
	"github.com/funtimecoding/soil/pkg/errors"
)

func (c *Client) MustMe() *discord.OAuth2User {
	result, e := c.Me()
	errors.PanicOnError(e)

	return result
}
