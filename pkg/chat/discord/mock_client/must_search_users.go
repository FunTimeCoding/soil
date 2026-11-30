package mock_client

import (
	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/snowflake/v2"
	"github.com/funtimecoding/soil/pkg/errors"
)

func (c *Client) MustSearchUsers(
	guild snowflake.ID,
	query string,
	limit int,
) []discord.Member {
	result, e := c.SearchUsers(guild, query, limit)
	errors.PanicOnError(e)

	return result
}
