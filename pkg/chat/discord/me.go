package discord

import (
	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/disgo/rest"
)

func (c *Client) Me() (*discord.OAuth2User, error) {
	result, e := c.client.GetCurrentUser("", rest.WithCtx(c.context))

	return result, wrapError(e)
}
