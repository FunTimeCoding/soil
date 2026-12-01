package mock_client

import "github.com/disgoorg/snowflake/v2"

func (c *Client) SetIcon(
	guild snowflake.ID,
	icon string,
) {
	for i := range c.guilds {
		if c.guilds[i].ID == guild {
			c.guilds[i].Icon = new(icon)
		}
	}
}
