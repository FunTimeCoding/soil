package mock_client

import (
	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/snowflake/v2"
)

func (c *Client) AddMember(
	guild snowflake.ID,
	identifier snowflake.ID,
	username string,
) {
	c.members[guild] = append(
		c.members[guild],
		discord.Member{User: discord.User{ID: identifier, Username: username}},
	)
}
