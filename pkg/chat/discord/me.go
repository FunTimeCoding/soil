package discord

import (
	"context"
	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/disgo/rest"
)

func (c *Client) Me(x context.Context) (*discord.OAuth2User, error) {
	result, e := c.client.GetCurrentUser("", rest.WithCtx(x))

	return result, wrapError(e)
}
