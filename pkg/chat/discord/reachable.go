package discord

import (
	"context"
	"github.com/disgoorg/disgo/rest"
)

func (c *Client) Reachable(x context.Context) error {
	_, e := c.client.GetCurrentUser("", rest.WithCtx(x))

	return wrapError(e)
}
