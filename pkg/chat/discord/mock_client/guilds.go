package mock_client

import "github.com/disgoorg/disgo/discord"

func (c *Client) Guilds() ([]discord.OAuth2Guild, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	return c.guilds, nil
}
