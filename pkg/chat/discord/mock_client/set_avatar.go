package mock_client

import "github.com/disgoorg/snowflake/v2"

func (c *Client) SetAvatar(
	channel snowflake.ID,
	message snowflake.ID,
	user snowflake.ID,
	avatar string,
) {
	for i := range c.messages[channel] {
		if c.messages[channel][i].ID == message {
			c.messages[channel][i].Author.ID = user
			c.messages[channel][i].Author.Avatar = new(avatar)
		}
	}
}
