package mock_client

import (
	"context"
	"github.com/disgoorg/disgo/discord"
)

func (c *Client) Me(x context.Context) (*discord.OAuth2User, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	return c.me, nil
}
