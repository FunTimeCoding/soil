package mock_client

import (
	"context"
	"github.com/disgoorg/disgo/discord"
)

func (c *Client) Guilds(x context.Context) ([]discord.OAuth2Guild, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	return c.guilds, nil
}
