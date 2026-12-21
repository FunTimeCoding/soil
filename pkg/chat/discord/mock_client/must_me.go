package mock_client

import (
	"context"
	"github.com/disgoorg/disgo/discord"
	"github.com/funtimecoding/soil/pkg/errors"
)

func (c *Client) MustMe(x context.Context) *discord.OAuth2User {
	result, e := c.Me(x)
	errors.Panic(e)

	return result
}
