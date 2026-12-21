package mock_client

import (
	"context"
	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/snowflake/v2"
	"github.com/funtimecoding/soil/pkg/errors"
)

func (c *Client) MustSearchUsers(
	x context.Context,
	guild snowflake.ID,
	query string,
	limit int,
) []discord.Member {
	result, e := c.SearchUsers(x, guild, query, limit)
	errors.Panic(e)

	return result
}
