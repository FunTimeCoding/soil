package mock_client

import (
	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/snowflake/v2"
)

func (c *Client) Channels(guild snowflake.ID) ([]discord.GuildChannel, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	return c.channels[guild], nil
}
