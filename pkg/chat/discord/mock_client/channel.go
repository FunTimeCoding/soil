package mock_client

import (
	"context"
	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/snowflake/v2"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
)

func (c *Client) Channel(x context.Context, identifier snowflake.ID) (discord.Channel, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	for _, channels := range c.channels {
		for _, h := range channels {
			if h.ID() == identifier {
				return h, nil
			}
		}
	}

	return nil, not_found.New("channel", identifier)
}
